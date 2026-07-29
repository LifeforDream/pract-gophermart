package accrualclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

type OrderInfo struct {
	Order   string          `json:"order"`
	Status  AccrOrderStatus `json:"status"`
	Accrual *float64        `json:"accrual,omitempty"`
}

type Client struct {
	baseUrl string
	http    *http.Client
}

func New(baseUrl string) *Client {
	return &Client{baseUrl: baseUrl, http: &http.Client{Timeout: 5 * time.Second}}
}

func (c *Client) GetOrder(ctx context.Context, number string) (*OrderInfo, error) {
	url := fmt.Sprintf("%s/api/orders/%s", c.baseUrl, number)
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
		seconds, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
		return nil, RateLimitError{RetryAfter: time.Duration(seconds) * time.Second}
	default:
		return nil, fmt.Errorf("accrual service return unexpected status %d", resp.StatusCode)
	}
}
