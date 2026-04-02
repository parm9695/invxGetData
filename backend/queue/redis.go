package queue

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type Job struct {
	ID              string    `json:"id"`
	FileType        string    `json:"file_type"`
	Mode            string    `json:"mode"`
	Filename        string    `json:"filename"`
	OutputFilename  string    `json:"output_filename,omitempty"`
	GCSInput        string    `json:"gcs_input"`
	GCSOutput       string    `json:"gcs_output,omitempty"`
	DateRangePreset string    `json:"date_range_preset,omitempty"`
	SearchFrom      string    `json:"search_from"`
	SearchTo        string    `json:"search_to"`
	Status          string    `json:"status"`
	Total           int       `json:"total"`
	Done            int       `json:"done"`
	Errors          int       `json:"errors"`
	CreatedAt       time.Time `json:"created_at"`
}

type Client struct {
	rdb            *redis.Client
	ttl            time.Duration
	redisAvailable bool
	mu             sync.RWMutex
	memoryJobs     map[string]memoryJob
	memorySubs     map[string]map[chan string]struct{}
}

type memoryJob struct {
	job       *Job
	expiresAt time.Time
}

func New() *Client {
	ttlHours, _ := strconv.Atoi(os.Getenv("REDIS_JOB_TTL_HOURS"))
	if ttlHours <= 0 {
		ttlHours = 24
	}

	opt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		opt = &redis.Options{Addr: "localhost:6379"}
	}

	rdb := redis.NewClient(opt)
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	redisAvailable := rdb.Ping(ctx).Err() == nil

	return &Client{
		rdb:            rdb,
		ttl:            time.Duration(ttlHours) * time.Hour,
		redisAvailable: redisAvailable,
		memoryJobs:     make(map[string]memoryJob),
		memorySubs:     make(map[string]map[chan string]struct{}),
	}
}

func (c *Client) SaveJob(ctx context.Context, job *Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}

	if c.redisAvailable {
		if err := c.rdb.Set(ctx, jobKey(job.ID), data, c.ttl).Err(); err == nil {
			_ = c.rdb.Publish(ctx, progressChannel(job.ID), data).Err()
			return nil
		} else {
			c.redisAvailable = false
		}
	}

	if c.ensureRedis(ctx) {
		if err := c.rdb.Set(ctx, jobKey(job.ID), data, c.ttl).Err(); err == nil {
			_ = c.rdb.Publish(ctx, progressChannel(job.ID), data).Err()
			return nil
		} else {
			c.redisAvailable = false
		}
	}

	c.saveJobMemory(job)
	c.publishMemory(job.ID, string(data))
	return nil
}

func (c *Client) GetJob(ctx context.Context, id string) (*Job, error) {
	if c.redisAvailable || c.ensureRedis(ctx) {
		data, err := c.rdb.Get(ctx, jobKey(id)).Bytes()
		if err == nil {
			var job Job
			return &job, json.Unmarshal(data, &job)
		}
		if err != redis.Nil {
			c.redisAvailable = false
		} else {
			return nil, nil
		}
	}

	job := c.getJobMemory(id)
	if job == nil {
		return nil, nil
	}
	return job, nil
}

func (c *Client) ListJobs(ctx context.Context, limit int) ([]*Job, error) {
	if limit <= 0 {
		limit = 50
	}

	jobs := make([]*Job, 0)
	seen := make(map[string]struct{})

	if c.redisAvailable || c.ensureRedis(ctx) {
		redisJobs, err := c.listJobsRedis(ctx)
		if err == nil {
			for _, job := range redisJobs {
				seen[job.ID] = struct{}{}
				jobs = append(jobs, job)
			}
		} else {
			c.redisAvailable = false
		}
	}

	for _, job := range c.listJobsMemory() {
		if _, exists := seen[job.ID]; exists {
			continue
		}
		jobs = append(jobs, job)
	}

	sort.Slice(jobs, func(i, j int) bool {
		return jobs[i].CreatedAt.After(jobs[j].CreatedAt)
	})

	if len(jobs) > limit {
		jobs = jobs[:limit]
	}

	return jobs, nil
}

func (c *Client) UpdateJobStatus(ctx context.Context, id, status string) error {
	job, err := c.GetJob(ctx, id)
	if err != nil || job == nil {
		return err
	}
	job.Status = status
	return c.SaveJob(ctx, job)
}

func (c *Client) Subscribe(ctx context.Context, id string) (<-chan string, func(), error) {
	if c.redisAvailable || c.ensureRedis(ctx) {
		updates, closeFn, ok := c.subscribeRedis(ctx, id)
		if ok {
			return updates, closeFn, nil
		}
	}

	return c.subscribeMemory(ctx, id)
}

func (c *Client) subscribeRedis(ctx context.Context, id string) (<-chan string, func(), bool) {
	pubsub := c.rdb.Subscribe(ctx, progressChannel(id))
	if _, err := pubsub.Receive(ctx); err != nil {
		c.redisAvailable = false
		_ = pubsub.Close()
		return nil, nil, false
	}

	updates := make(chan string)
	go func() {
		defer close(updates)
		for msg := range pubsub.Channel() {
			select {
			case updates <- msg.Payload:
			case <-ctx.Done():
				return
			}
		}
	}()

	return updates, func() {
		_ = pubsub.Close()
	}, true
}

func (c *Client) subscribeMemory(ctx context.Context, id string) (<-chan string, func(), error) {
	updates := make(chan string, 16)
	var closeOnce sync.Once
	c.mu.Lock()
	if c.memorySubs[id] == nil {
		c.memorySubs[id] = make(map[chan string]struct{})
	}
	c.memorySubs[id][updates] = struct{}{}
	c.mu.Unlock()

	closeFn := func() {
		closeOnce.Do(func() {
			c.mu.Lock()
			if subs, ok := c.memorySubs[id]; ok {
				delete(subs, updates)
				if len(subs) == 0 {
					delete(c.memorySubs, id)
				}
			}
			c.mu.Unlock()
			close(updates)
		})
	}

	go func() {
		<-ctx.Done()
		closeFn()
	}()

	return updates, closeFn, nil
}

func (c *Client) PublishProgress(ctx context.Context, id string, job *Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}

	if c.redisAvailable || c.ensureRedis(ctx) {
		if err := c.rdb.Publish(ctx, progressChannel(id), data).Err(); err == nil {
			return nil
		} else {
			c.redisAvailable = false
		}
	}

	c.publishMemory(id, string(data))
	return nil
}

func jobKey(id string) string {
	return fmt.Sprintf("job:%s", id)
}

func progressChannel(id string) string {
	return fmt.Sprintf("job-progress:%s", id)
}

// EnqueueCeleryTask publishes a Celery task message to Redis using the
// JSON envelope expected by Kombu/Celery's Redis transport.
func (c *Client) EnqueueCeleryTask(ctx context.Context, jobID, fileType, mode, gcsInput string) error {
	if !c.redisAvailable && !c.ensureRedis(ctx) {
		return fmt.Errorf("redis queue unavailable: start Redis on localhost:6379 or set REDIS_URL")
	}

	bodyPayload := []any{
		[]any{jobID, fileType, mode, gcsInput},
		map[string]any{},
		map[string]any{
			"callbacks": nil,
			"errbacks":  nil,
			"chain":     nil,
			"chord":     nil,
		},
	}
	bodyJSON, err := json.Marshal(bodyPayload)
	if err != nil {
		return err
	}

	replyTo := fmt.Sprintf("reply-%s", jobID)
	deliveryTag := fmt.Sprintf("delivery-%s", jobID)
	message := map[string]any{
		"body":             base64.StdEncoding.EncodeToString(bodyJSON),
		"content-encoding": "utf-8",
		"content-type":     "application/json",
		"headers": map[string]any{
			"lang":                  "py",
			"task":                  "workers.run_job",
			"id":                    jobID,
			"shadow":                nil,
			"eta":                   nil,
			"expires":               nil,
			"group":                 nil,
			"group_index":           nil,
			"retries":               0,
			"timelimit":             []any{nil, nil},
			"root_id":               jobID,
			"parent_id":             nil,
			"argsrepr":              fmt.Sprintf("[%q, %q, %q, %q]", jobID, fileType, mode, gcsInput),
			"kwargsrepr":            "{}",
			"origin":                "go-backend",
			"ignore_result":         false,
			"replaced_task_nesting": 0,
			"stamped_headers":       nil,
			"stamps":                map[string]any{},
		},
		"properties": map[string]any{
			"correlation_id": jobID,
			"reply_to":       replyTo,
			"delivery_mode":  2,
			"delivery_info": map[string]any{
				"exchange":    "",
				"routing_key": "celery",
			},
			"priority":      0,
			"body_encoding": "base64",
			"delivery_tag":  deliveryTag,
		},
	}

	msgData, err := json.Marshal(message)
	if err != nil {
		return err
	}

	// Push to celery queue
	if err := c.rdb.LPush(ctx, "celery", msgData).Err(); err != nil {
		c.redisAvailable = false
		return fmt.Errorf("redis queue unavailable: %w", err)
	}

	return nil
}

func (c *Client) saveJobMemory(job *Job) {
	clone := *job
	c.mu.Lock()
	c.memoryJobs[job.ID] = memoryJob{
		job:       &clone,
		expiresAt: time.Now().Add(c.ttl),
	}
	c.mu.Unlock()
}

func (c *Client) getJobMemory(id string) *Job {
	c.mu.RLock()
	entry, ok := c.memoryJobs[id]
	c.mu.RUnlock()
	if !ok {
		return nil
	}
	if time.Now().After(entry.expiresAt) {
		c.mu.Lock()
		delete(c.memoryJobs, id)
		c.mu.Unlock()
		return nil
	}
	clone := *entry.job
	return &clone
}

func (c *Client) listJobsMemory() []*Job {
	now := time.Now()
	jobs := make([]*Job, 0, len(c.memoryJobs))
	expired := make([]string, 0)

	c.mu.RLock()
	for id, entry := range c.memoryJobs {
		if now.After(entry.expiresAt) {
			expired = append(expired, id)
			continue
		}

		clone := *entry.job
		jobs = append(jobs, &clone)
	}
	c.mu.RUnlock()

	if len(expired) > 0 {
		c.mu.Lock()
		for _, id := range expired {
			delete(c.memoryJobs, id)
		}
		c.mu.Unlock()
	}

	return jobs
}

func (c *Client) listJobsRedis(ctx context.Context) ([]*Job, error) {
	keys, err := c.rdb.Keys(ctx, "job:*").Result()
	if err != nil {
		return nil, err
	}
	if len(keys) == 0 {
		return []*Job{}, nil
	}

	values, err := c.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	jobs := make([]*Job, 0, len(values))
	for _, value := range values {
		payload, ok := value.(string)
		if !ok || payload == "" {
			continue
		}

		var job Job
		if err := json.Unmarshal([]byte(payload), &job); err != nil {
			continue
		}
		jobs = append(jobs, &job)
	}

	return jobs, nil
}

func (c *Client) publishMemory(id, payload string) {
	c.mu.RLock()
	subs := c.memorySubs[id]
	channels := make([]chan string, 0, len(subs))
	for ch := range subs {
		channels = append(channels, ch)
	}
	c.mu.RUnlock()

	for _, ch := range channels {
		select {
		case ch <- payload:
		default:
		}
	}
}

func (c *Client) ensureRedis(ctx context.Context) bool {
	if c.rdb == nil {
		return false
	}
	if c.redisAvailable {
		return true
	}
	if ctx == nil {
		ctx = context.Background()
	}
	pingCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	if err := c.rdb.Ping(pingCtx).Err(); err != nil {
		return false
	}
	c.redisAvailable = true
	return true
}
