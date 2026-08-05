package accrualclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

var ErrOrderNotRegistered = errors.New("order not registered in accrual service")

type RateLimitError struct {
	RetryAfter time.Duration
}

func (e RateLimitError) Error() string {
	return fmt.Sprintf("rate limited, retry after %s", e.RetryAfter)
}

// AccrOrderStatus represents status of the order in GopherMart system
type AccrOrderStatus string

const (
	AccrOrderStatusReg        AccrOrderStatus = "REGISTERED"
	AccrOrderStatusInvalid    AccrOrderStatus = "INVALID"
	AccrOrderStatusProcessing AccrOrderStatus = "PROCESSING"
	AccrOrderStatusProcessed  AccrOrderStatus = "PROCESSED"
)

func (o AccrOrderStatus) IsTerminal() bool {
	if o == AccrOrderStatusProcessed || o == AccrOrderStatusInvalid {
		return true
	}
	return false
}

type OrderInfo struct {
	Order   string          `json:"order"`
	Status  AccrOrderStatus `json:"status"`
	Accrual *float64        `json:"accrual,omitempty"`
}

type Client struct {
	baseURL string
	http    *http.Client
	logger  *slog.Logger
}

func New(baseURL string, logger *slog.Logger) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{Timeout: 5 * time.Second}, logger: logger}
}

func (c *Client) GetOrder(ctx context.Context, number string) (*OrderInfo, error) {
	url := fmt.Sprintf("%s/api/orders/%s", c.baseURL, number)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		var info OrderInfo
		if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
			return nil, err
		}
		return &info, nil
	case http.StatusNoContent:
		return nil, ErrOrderNotRegistered
	case http.StatusTooManyRequests:
		seconds, err := strconv.Atoi(resp.Header.Get("Retry-After"))
		if err != nil {
			c.logger.Warn("malformed Retry-After header", "error", err)
			seconds = 2 // some default
		}
		return nil, RateLimitError{RetryAfter: time.Duration(seconds) * time.Second}
	default:
		return nil, fmt.Errorf("accrual service returned unexpected status %d", resp.StatusCode)
	}
}
