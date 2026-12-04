package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"
)

func Test(t *testing.T) {
	url := "http://localhost:8080/api/seckill"
	concurrency := 1000
	var wg sync.WaitGroup
	start := time.Now()

	for i := 1; i <= concurrency; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			body := map[string]int64{
				"product_id": 1,
				"user_id":    int64(userID),
			}
			jsonBody, _ := json.Marshal(body)

			resp, err := http.Post(url,
				"application/json",
				bytes.NewBuffer(jsonBody))

			if err != nil {
				return
			}
			defer resp.Body.Close()
			io.ReadAll(resp.Body)
		}(i)
	}

	wg.Wait()
	fmt.Printf("完成 %d 次请求，总耗时: %v\n", concurrency, time.Since(start))
}
