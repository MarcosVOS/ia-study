package smtp

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// startMailpit runs the compose mailpit image and returns its SMTP address and API URL.
func startMailpit(t *testing.T) (smtpAddr, api string) {
	t.Helper()
	ctx := context.Background()
	ctr, err := testcontainers.Run(ctx, testsupport.ComposeImage(t, "mailpit"),
		testcontainers.WithExposedPorts("1025/tcp", "8025/tcp"),
		testcontainers.WithWaitStrategy(wait.ForHTTP("/readyz").WithPort("8025/tcp").WithStartupTimeout(time.Minute)),
	)
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatal(err)
	}
	smtpAddr, err = ctr.PortEndpoint(ctx, "1025/tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	api, err = ctr.PortEndpoint(ctx, "8025/tcp", "http")
	if err != nil {
		t.Fatal(err)
	}
	return smtpAddr, api
}

func getJSON(t *testing.T, url string, v any) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		t.Fatalf("%s: %v", url, err)
	}
}

type address struct{ Name, Address string }

func TestSend(t *testing.T) {
	addr, api := startMailpit(t)
	m, err := New(addr, "IA Study <nao-responda@iastudy.local>")
	if err != nil {
		t.Fatal(err)
	}
	text := "Olá,\n\nabra o link:\n\nhttp://localhost:5173/nova-senha#token=abc\n\nEle vale por 1 hora e só pode ser usado uma vez.\n"
	// A subject outside ASCII, so its UTF-8 encoding is exercised.
	msg := app.Message{To: "ana@x.com", Subject: "Redefinição de senha — IA Study", Text: text}
	if err := m.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send = %v", err)
	}

	var list struct {
		Messages []struct{ ID string }
	}
	getJSON(t, api+"/api/v1/messages", &list)
	if len(list.Messages) != 1 {
		t.Fatalf("messages in Mailpit: %d, want 1", len(list.Messages))
	}
	var got struct {
		From    address
		To      []address
		Subject string
		Text    string
	}
	getJSON(t, api+"/api/v1/message/"+list.Messages[0].ID, &got)
	if got.From != (address{"IA Study", "nao-responda@iastudy.local"}) {
		t.Errorf("From %+v", got.From)
	}
	if len(got.To) != 1 || got.To[0].Address != "ana@x.com" {
		t.Errorf("To %+v, want ana@x.com", got.To)
	}
	if got.Subject != msg.Subject {
		t.Errorf("Subject %q, want %q", got.Subject, msg.Subject)
	}
	if strings.ReplaceAll(got.Text, "\r\n", "\n") != text {
		t.Errorf("Text %q, want %q", got.Text, text)
	}

	t.Run("closed_port", func(t *testing.T) {
		m, err := New("127.0.0.1:1", "IA Study <nao-responda@iastudy.local>")
		if err != nil {
			t.Fatal(err)
		}
		if err := m.Send(context.Background(), msg); err == nil {
			t.Fatal("Send to a closed port = nil, want an error")
		}
	})
}
