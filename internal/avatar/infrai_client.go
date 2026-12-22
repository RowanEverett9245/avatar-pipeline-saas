package avatar

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	key     string
	http    *http.Client
}

type Envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

func imageRef(image string) map[string]string {
	if comma := strings.Index(image, ","); strings.HasPrefix(image, "data:") && comma >= 0 {
		return map[string]string{"base64": image[comma+1:]}
	}
	return map[string]string{"image_id": image}
}

func NewClient(httpClient *http.Client) (*Client, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{baseURL: "https://api.infrai.cc/v1", key: key, http: httpClient}, nil
}

func (c *Client) call(method, path string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequest(method, c.baseURL+path, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		res, err := c.http.Do(req)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return readErr
		}
		var env Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			if res.StatusCode >= 500 {
				return fmt.Errorf("infrai transport status %d", res.StatusCode)
			}
			return fmt.Errorf("invalid Infrai envelope: %w", err)
		}
		if !env.OK {
			return fmt.Errorf("infrai request rejected (status %d): %s", res.StatusCode, string(env.Error))
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt < 3 {
			delay := time.Duration(1<<attempt) * 100 * time.Millisecond
			if seconds, parseErr := strconv.Atoi(res.Header.Get("Retry-After")); parseErr == nil && seconds > 0 {
				delay = time.Duration(seconds) * time.Second
			}
			time.Sleep(delay)
			continue
		}
		if res.StatusCode >= 500 {
			return fmt.Errorf("infrai transport status %d", res.StatusCode)
		}
		if out != nil && len(env.Data) > 0 {
			return json.Unmarshal(env.Data, out)
		}
		return nil
	}
	return fmt.Errorf("request retry budget exhausted")
}

func (c *Client) Upload(file, filename string) (string, error) {
	var result struct {
		Image string `json:"url"`
	}
	err := c.call(http.MethodPost, "/image/upload", map[string]any{"file": file, "filename": filename}, &result)
	return result.Image, err
}

func (c *Client) Crop(image string, aspect string) (string, error) {
	var result struct {
		Image string `json:"url"`
	}
	err := c.call(http.MethodPost, "/image/smart_crop", map[string]any{"image": imageRef(image), "aspect": aspect}, &result)
	return result.Image, err
}

func (c *Client) Resize(image string, width, height int) (string, error) {
	var result struct {
		Image string `json:"url"`
	}
	body := map[string]any{"image": imageRef(image), "width": width, "height": height, "fit": "cover", "enlarge": false, "format": "webp", "store": false}
	err := c.call(http.MethodPost, "/image/resize", body, &result)
	return result.Image, err
}

func (c *Client) UpdateUser(userID, avatar string) error {
	return c.call(http.MethodPatch, "/auth/user/update/"+userID, map[string]any{"user_id": userID, "metadata": map[string]any{"avatar": avatar}}, nil)
}
