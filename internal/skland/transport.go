package skland

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// rawResponse 保留原始响应体，便于按不同接口的响应格式分别解析。
type rawResponse struct {
	statusCode int
	body       []byte
}

// doRaw 发起一次请求并返回原始响应体。
//
// 注意：请求头里手动设置了 accept-encoding: gzip（与上游一致），
// 此时 Go 的 http.Client 不会自动解压响应，需要我们自己按 Content-Encoding 解压，
// 否则会拿到 gzip 压缩后的乱码字节。
func (c *Client) doRaw(method, fullURL string, headers map[string]string, body []byte) (*rawResponse, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, fullURL, reader)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var bodyReader io.Reader = resp.Body
	// 若响应被 gzip 压缩，则自动解压。
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Encoding")), "gzip") {
		gz, err := gzip.NewReader(resp.Body)
		if err == nil {
			defer gz.Close()
			bodyReader = gz
		}
	}

	raw, err := io.ReadAll(bodyReader)
	if err != nil {
		return nil, err
	}
	return &rawResponse{statusCode: resp.StatusCode, body: raw}, nil
}

// zonaiResponse 是 zonai 接口的通用响应（code/message/data）。
type zonaiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// parseZonai 解析 zonai 响应。
func parseZonai(r *rawResponse) (*zonaiResponse, error) {
	var ar zonaiResponse
	if err := json.Unmarshal(r.body, &ar); err != nil {
		return nil, fmt.Errorf("解析响应失败 (HTTP %d): %s", r.statusCode, string(r.body))
	}
	return &ar, nil
}

// nowUnix 返回当前秒级时间戳。
func nowUnix() int64 { return time.Now().Unix() }
