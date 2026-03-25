package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	defaultBaseURL        = "http://localhost:8080"
	defaultRoomCount      = 50
	defaultDateCount      = 7
	defaultSteadyRPS      = 100
	defaultSteadyDuration = time.Minute
	defaultStressDuration = 60 * time.Second
	defaultRequestTimeout = 5 * time.Second
	successThreshold      = 99.9
	p95Threshold          = 200 * time.Millisecond
)

var defaultStressRates = []int{50, 100, 150, 200, 300}

type config struct {
	baseURL        string
	roomCount      int
	dateCount      int
	steadyRPS      int
	steadyDuration time.Duration
	stressDuration time.Duration
	requestTimeout time.Duration
	stressRates    []int
	scheduleStart  string
	scheduleEnd    string
}

type scenario struct {
	userToken string
	roomIDs   []string
	dates     []string
}

type attackSummary struct {
	name         string
	rate         int
	duration     time.Duration
	requests     int
	successes    int
	successRate  float64
	meanLatency  time.Duration
	p95Latency   time.Duration
	p99Latency   time.Duration
	maxLatency   time.Duration
	throughput   float64
	statusCodes  map[int]int
	latencies    []time.Duration
	totalLatency time.Duration
}

type slotsTargeter struct {
	baseURL string
	token   string
	roomIDs []string
	dates   []string
	random  *rand.Rand
	mu      sync.Mutex
}

type tokenResponse struct {
	Token string `json:"token"`
}

type roomResponse struct {
	Room *struct {
		ID string `json:"id"`
	} `json:"room"`
}

type scheduleResponse struct {
	Schedule *struct {
		ID string `json:"id"`
	} `json:"schedule"`
}

func main() {
	cfg, err := parseConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid configuration: %v\n", err)
		os.Exit(1)
	}

	if err := run(context.Background(), cfg); err != nil {
		fmt.Fprintf(os.Stderr, "load test failed: %v\n", err)
		os.Exit(1)
	}
}

func parseConfig() (*config, error) {
	baseURL := defaultBaseURL
	if envBaseURL := strings.TrimSpace(os.Getenv("BASE_URL")); envBaseURL != "" {
		baseURL = envBaseURL
	}

	stressRatesValue := joinInts(defaultStressRates)

	cfg := &config{}
	flag.StringVar(&cfg.baseURL, "base-url", baseURL, "base service URL")
	flag.IntVar(&cfg.roomCount, "rooms", defaultRoomCount, "number of rooms to create for the scenario")
	flag.IntVar(&cfg.dateCount, "days", defaultDateCount, "number of future dates to query")
	flag.IntVar(&cfg.steadyRPS, "steady-rps", defaultSteadyRPS, "baseline steady-state RPS")
	flag.DurationVar(&cfg.steadyDuration, "steady-duration", defaultSteadyDuration, "baseline steady-state duration")
	flag.DurationVar(&cfg.stressDuration, "stress-duration", defaultStressDuration, "duration of each stress step")
	flag.DurationVar(&cfg.requestTimeout, "timeout", defaultRequestTimeout, "per-request timeout")
	flag.StringVar(&stressRatesValue, "stress-rates", stressRatesValue, "comma-separated stress profile RPS values")
	flag.StringVar(&cfg.scheduleStart, "schedule-start", "09:00", "room schedule start time in HH:MM")
	flag.StringVar(&cfg.scheduleEnd, "schedule-end", "19:00", "room schedule end time in HH:MM")
	flag.Parse()

	var err error
	cfg.baseURL, err = normalizeBaseURL(cfg.baseURL)
	if err != nil {
		return nil, err
	}

	cfg.stressRates, err = parseStressRates(stressRatesValue)
	if err != nil {
		return nil, err
	}

	if cfg.roomCount <= 0 {
		return nil, fmt.Errorf("rooms must be greater than 0")
	}
	if cfg.dateCount <= 0 {
		return nil, fmt.Errorf("days must be greater than 0")
	}
	if cfg.steadyRPS <= 0 {
		return nil, fmt.Errorf("steady-rps must be greater than 0")
	}
	if cfg.steadyDuration <= 0 {
		return nil, fmt.Errorf("steady-duration must be greater than 0")
	}
	if cfg.stressDuration <= 0 {
		return nil, fmt.Errorf("stress-duration must be greater than 0")
	}
	if cfg.requestTimeout <= 0 {
		return nil, fmt.Errorf("timeout must be greater than 0")
	}

	return cfg, nil
}

func run(ctx context.Context, cfg *config) error {
	client := &http.Client{Timeout: cfg.requestTimeout}

	fmt.Printf("Preparing scenario against %s\n", cfg.baseURL)
	scenarioData, err := prepareScenario(ctx, client, cfg)
	if err != nil {
		return err
	}

	fmt.Println()
	fmt.Printf("Baseline profile: %d RPS for %s\n", cfg.steadyRPS, cfg.steadyDuration)
	baselineTargeter := newSlotsTargeter(cfg.baseURL, scenarioData.userToken, scenarioData.roomIDs, scenarioData.dates)
	baselineSummary := runAttack("baseline", cfg.steadyRPS, cfg.steadyDuration, cfg.requestTimeout, baselineTargeter)
	printSummary(baselineSummary)

	if err := baselineSummary.validate(); err != nil {
		return err
	}

	fmt.Println()
	fmt.Printf("Stress profile: %s RPS, %s per step\n", joinInts(cfg.stressRates), cfg.stressDuration)
	for _, rate := range cfg.stressRates {
		targeter := newSlotsTargeter(cfg.baseURL, scenarioData.userToken, scenarioData.roomIDs, scenarioData.dates)
		summary := runAttack(fmt.Sprintf("stress-%drps", rate), rate, cfg.stressDuration, cfg.requestTimeout, targeter)
		printSummary(summary)
		fmt.Println()
	}

	return nil
}

func prepareScenario(ctx context.Context, client *http.Client, cfg *config) (*scenario, error) {
	adminToken, err := dummyLogin(ctx, client, cfg.baseURL, "admin")
	if err != nil {
		return nil, err
	}

	userToken, err := dummyLogin(ctx, client, cfg.baseURL, "user")
	if err != nil {
		return nil, err
	}

	roomIDs, err := createRoomsWithSchedules(ctx, client, cfg, adminToken)
	if err != nil {
		return nil, err
	}

	return &scenario{
		userToken: userToken,
		roomIDs:   roomIDs,
		dates:     nextDates(cfg.dateCount),
	}, nil
}

func dummyLogin(ctx context.Context, client *http.Client, baseURL, role string) (string, error) {
	payload := map[string]string{"role": role}
	response := tokenResponse{}
	if err := doJSON(ctx, client, http.MethodPost, baseURL+"/dummyLogin", payload, "", http.StatusOK, &response); err != nil {
		return "", fmt.Errorf("dummyLogin(%s): %w", role, err)
	}
	if strings.TrimSpace(response.Token) == "" {
		return "", fmt.Errorf("dummyLogin(%s): empty token", role)
	}

	return response.Token, nil
}

func createRoomsWithSchedules(ctx context.Context, client *http.Client, cfg *config, adminToken string) ([]string, error) {
	roomIDs := make([]string, 0, cfg.roomCount)
	prefix := fmt.Sprintf("vegeta-%d", time.Now().UTC().UnixNano())

	for index := 1; index <= cfg.roomCount; index++ {
		roomID, err := createRoom(ctx, client, cfg.baseURL, adminToken, prefix, index)
		if err != nil {
			return nil, err
		}

		if err := createSchedule(ctx, client, cfg.baseURL, adminToken, roomID, cfg.scheduleStart, cfg.scheduleEnd); err != nil {
			return nil, err
		}

		roomIDs = append(roomIDs, roomID)
	}

	return roomIDs, nil
}

func createRoom(ctx context.Context, client *http.Client, baseURL, token, prefix string, index int) (string, error) {
	payload := map[string]any{
		"name":        fmt.Sprintf("%s-room-%02d", prefix, index),
		"description": fmt.Sprintf("Vegeta load room %02d", index),
		"capacity":    8,
	}

	response := roomResponse{}
	if err := doJSON(ctx, client, http.MethodPost, baseURL+"/rooms/create", payload, token, http.StatusCreated, &response); err != nil {
		return "", fmt.Errorf("create room %d: %w", index, err)
	}
	if response.Room == nil || strings.TrimSpace(response.Room.ID) == "" {
		return "", fmt.Errorf("create room %d: missing room id", index)
	}

	return response.Room.ID, nil
}

func createSchedule(ctx context.Context, client *http.Client, baseURL, token, roomID, startTime, endTime string) error {
	payload := map[string]any{
		"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
		"startTime":  startTime,
		"endTime":    endTime,
	}

	response := scheduleResponse{}
	endpoint := fmt.Sprintf("%s/rooms/%s/schedule/create", baseURL, roomID)
	if err := doJSON(ctx, client, http.MethodPost, endpoint, payload, token, http.StatusCreated, &response); err != nil {
		return fmt.Errorf("create schedule for room %s: %w", roomID, err)
	}
	if response.Schedule == nil || strings.TrimSpace(response.Schedule.ID) == "" {
		return fmt.Errorf("create schedule for room %s: missing schedule id", roomID)
	}

	return nil
}

func doJSON(
	ctx context.Context,
	client *http.Client,
	method string,
	endpoint string,
	body any,
	token string,
	wantStatus int,
	out any,
) error {
	var requestBody *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		requestBody = bytes.NewReader(payload)
	} else {
		requestBody = bytes.NewReader(nil)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, requestBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if strings.TrimSpace(token) != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("perform request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != wantStatus {
		var raw map[string]any
		if decodeErr := json.NewDecoder(resp.Body).Decode(&raw); decodeErr == nil {
			return fmt.Errorf("unexpected status %d: %v", resp.StatusCode, raw)
		}
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	if out == nil {
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}

func newSlotsTargeter(baseURL, token string, roomIDs, dates []string) vegeta.Targeter {
	targeter := &slotsTargeter{
		baseURL: baseURL,
		token:   token,
		roomIDs: append([]string(nil), roomIDs...),
		dates:   append([]string(nil), dates...),
		random:  rand.New(rand.NewSource(time.Now().UTC().UnixNano())),
	}

	return targeter.Target
}

func (t *slotsTargeter) Target(target *vegeta.Target) error {
	if len(t.roomIDs) == 0 {
		return errors.New("no room ids configured")
	}
	if len(t.dates) == 0 {
		return errors.New("no dates configured")
	}

	roomID, date := t.pick()
	target.Method = http.MethodGet
	target.URL = fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", t.baseURL, roomID, date)
	target.Header = http.Header{
		"Authorization": []string{"Bearer " + t.token},
		"Accept":        []string{"application/json"},
	}

	return nil
}

func (t *slotsTargeter) pick() (string, string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	roomID := t.roomIDs[t.random.Intn(len(t.roomIDs))]
	date := t.dates[t.random.Intn(len(t.dates))]
	return roomID, date
}

func runAttack(name string, rate int, duration time.Duration, timeout time.Duration, targeter vegeta.Targeter) *attackSummary {
	attacker := vegeta.NewAttacker(vegeta.Timeout(timeout))
	summary := &attackSummary{
		name:        name,
		rate:        rate,
		duration:    duration,
		statusCodes: make(map[int]int),
	}

	startedAt := time.Now()
	results := attacker.Attack(targeter, vegeta.Rate{Freq: rate, Per: time.Second}, duration, name)
	for result := range results {
		summary.add(result)
	}
	summary.finalize(time.Since(startedAt))

	return summary
}

func (s *attackSummary) add(result *vegeta.Result) {
	if result == nil {
		return
	}

	s.requests++
	s.totalLatency += result.Latency
	s.latencies = append(s.latencies, result.Latency)
	if result.Latency > s.maxLatency {
		s.maxLatency = result.Latency
	}

	code := int(result.Code)
	s.statusCodes[code]++
	if result.Code == http.StatusOK && result.Error == "" {
		s.successes++
	}
}

func (s *attackSummary) finalize(elapsed time.Duration) {
	if s.requests == 0 {
		return
	}

	sort.Slice(s.latencies, func(i, j int) bool {
		return s.latencies[i] < s.latencies[j]
	})

	s.successRate = (float64(s.successes) / float64(s.requests)) * 100
	s.meanLatency = time.Duration(int64(s.totalLatency) / int64(s.requests))
	s.p95Latency = percentile(s.latencies, 0.95)
	s.p99Latency = percentile(s.latencies, 0.99)

	if elapsed > 0 {
		s.throughput = float64(s.requests) / elapsed.Seconds()
	}
}

func (s *attackSummary) validate() error {
	var violations []string

	if s.successRate < successThreshold {
		violations = append(violations, fmt.Sprintf("success rate %.3f%% is below %.1f%%", s.successRate, successThreshold))
	}
	if s.p95Latency > p95Threshold {
		violations = append(violations, fmt.Sprintf("p95 latency %s is above %s", s.p95Latency, p95Threshold))
	}

	if len(violations) == 0 {
		return nil
	}

	return fmt.Errorf("%s thresholds failed: %s", s.name, strings.Join(violations, "; "))
}

func printSummary(summary *attackSummary) {
	if summary == nil {
		return
	}

	fmt.Printf("[%s] target=%d RPS duration=%s\n", summary.name, summary.rate, summary.duration)
	fmt.Printf("  success rate: %.3f%%\n", summary.successRate)
	fmt.Printf("  mean latency: %s\n", summary.meanLatency)
	fmt.Printf("  p95 latency:  %s\n", summary.p95Latency)
	fmt.Printf("  p99 latency:  %s\n", summary.p99Latency)
	fmt.Printf("  max latency:  %s\n", summary.maxLatency)
	fmt.Printf("  throughput:   %.2f req/s\n", summary.throughput)
	fmt.Printf("  requests:     %d\n", summary.requests)
	fmt.Printf("  status codes: %s\n", formatStatusCodes(summary.statusCodes))
}

func formatStatusCodes(values map[int]int) string {
	if len(values) == 0 {
		return "none"
	}

	codes := make([]int, 0, len(values))
	for code := range values {
		codes = append(codes, code)
	}
	sort.Ints(codes)

	parts := make([]string, 0, len(codes))
	for _, code := range codes {
		label := strconv.Itoa(code)
		if code == 0 {
			label = "transport_error"
		}
		parts = append(parts, fmt.Sprintf("%s=%d", label, values[code]))
	}

	return strings.Join(parts, ", ")
}

func percentile(values []time.Duration, p float64) time.Duration {
	if len(values) == 0 {
		return 0
	}
	if p <= 0 {
		return values[0]
	}
	if p >= 1 {
		return values[len(values)-1]
	}

	index := int(math.Ceil(p*float64(len(values)))) - 1
	if index < 0 {
		index = 0
	}
	if index >= len(values) {
		index = len(values) - 1
	}

	return values[index]
}

func nextDates(count int) []string {
	dates := make([]string, 0, count)
	now := time.Now().UTC()

	for day := 1; day <= count; day++ {
		date := now.AddDate(0, 0, day)
		dates = append(dates, date.Format("2006-01-02"))
	}

	return dates
}

func normalizeBaseURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("base-url is required")
	}
	if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
		value = "http://" + value
	}

	parsed, err := url.Parse(value)
	if err != nil {
		return "", fmt.Errorf("parse base-url: %w", err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("base-url must include scheme and host")
	}

	return strings.TrimRight(parsed.String(), "/"), nil
}

func parseStressRates(value string) ([]int, error) {
	parts := strings.Split(value, ",")
	rates := make([]int, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		rate, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("parse stress rate %q: %w", part, err)
		}
		if rate <= 0 {
			return nil, fmt.Errorf("stress rates must be greater than 0")
		}

		rates = append(rates, rate)
	}

	if len(rates) == 0 {
		return nil, fmt.Errorf("at least one stress rate is required")
	}

	return rates, nil
}

func joinInts(values []int) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, strconv.Itoa(value))
	}

	return strings.Join(parts, ",")
}
