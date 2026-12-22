// Package apiclient gọi GoLib API từ CLI.
package apiclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Book là sách nhận từ GET /books.
type Book struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Available int    `json:"available"`
}

// client tạo một lần, dùng lại cho mọi request (an toàn đồng thời).
var client = &http.Client{Timeout: 5 * time.Second}

// ListBooks gọi GET <baseURL>/books.
func ListBooks(baseURL string) ([]Book, error) {
	resp, err := client.Get(baseURL + "/books")
	if err != nil {
		return nil, err // lỗi mạng, timeout...
	}
	defer resp.Body.Close() // luôn đóng body khi err == nil
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET /books: %s", resp.Status)
	}
	var books []Book
	if err := json.NewDecoder(resp.Body).Decode(&books); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return books, nil
}

// Health gọi GET <url>/health với thời hạn 2 giây gắn vào ctx của request.
func Health(ctx context.Context, c *http.Client, url string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/health", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return err // errors.Is(err, context.DeadlineExceeded)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health: %s", resp.Status)
	}
	return nil
}

// NewClient dựng client riêng dựa trên bản sao DefaultTransport.
func NewClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConnsPerHost = 20 // mặc định chỉ 2
	tr.ResponseHeaderTimeout = 5 * time.Second
	return &http.Client{Transport: tr, Timeout: 10 * time.Second}
}
