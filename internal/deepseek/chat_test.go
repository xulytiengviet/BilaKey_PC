package deepseek

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConversationAndStream(t *testing.T) {
	for _, task := range []string{Chat, Translate, Proofread} {
		t.Run(task, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer fixture" {
					t.Error("request")
				}
				var body struct {
					Messages []Message
					Model    string
					Stream   bool
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				want := 2
				if task == Chat {
					want = 4
				}
				if len(body.Messages) != want || body.Model != DefaultModel || !body.Stream || body.Messages[want-1].Content != "Chào" {
					t.Error(body)
				}
				if task == Translate && !strings.Contains(body.Messages[0].Content, "Anh") {
					t.Error(body)
				}
				fmt.Fprint(w, ": ping\n\ndata: {\"choices\":[{\"delta\":{\"reasoning_content\":\"ẩn\"}}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"Xin \"}}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"chào\"}}]}\n\ndata: [DONE]\n\n")
			}))
			defer srv.Close()
			var updates []string
			out, err := stream(context.Background(), srv.Client(), srv.URL, "fixture", DefaultModel, task, "Anh", "Chào", []Message{{"user", "A"}, {"assistant", "B"}}, func(s string) { updates = append(updates, s) })
			if err != nil || out != "Xin chào" || len(updates) != 2 {
				t.Fatal(out, err, updates)
			}
		})
	}
}
func TestIncompleteAndUnauthorized(t *testing.T) {
	for _, status := range []int{200, 401, 429} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			fmt.Fprint(w, "data: {\"choices\":[]}\n")
		}))
		_, err := stream(context.Background(), srv.Client(), srv.URL, "fixture", DefaultModel, Chat, "", "Hi", nil, nil)
		srv.Close()
		if err == nil {
			t.Fatal(status)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := stream(ctx, http.DefaultClient, "http://127.0.0.1", "fixture", DefaultModel, Chat, "", "Hi", nil, nil); err != context.Canceled {
		t.Fatal(err)
	}
}
