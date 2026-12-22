package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

func hashGame(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// Fixed private Supabase bucket. Neither credential nor signed path goes to the client.
func storage(ctx context.Context, path string, body []byte) ([]byte, error) {
	secret := os.Getenv("J2ME_STORAGE_KEY")
	if sealed := os.Getenv("J2ME_STORAGE_SEALED"); sealed != "" {
		var err error
		secret, err = storageKey(sealed)
		if err != nil {
			return nil, invalid
		}
	}
	if secret == "" || !strings.HasPrefix(authURL, "https://") {
		return nil, invalid
	}
	method := "POST"
	if body == nil {
		method = "GET"
	}
	req, e := http.NewRequestWithContext(ctx, method, authURL+"/storage/v1"+path, bytes.NewReader(body))
	if e != nil {
		return nil, invalid
	}
	if body != nil || path == "/bucket/j2me" {
		req.Header.Set("apikey", secret)
		if !strings.HasPrefix(secret, "sb_secret_") {
			req.Header.Set("Authorization", "Bearer "+secret)
		}
		req.Header.Set("Content-Type", "application/octet-stream")
		if strings.HasPrefix(path, "/object/sign/") {
			req.Header.Set("Content-Type", "application/json")
		}
	}
	res, e := client.Do(req)
	if e != nil {
		return nil, invalid
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return nil, invalid
	}
	return io.ReadAll(io.LimitReader(res.Body, 6<<20))
}
func fetchGame(ctx context.Context, key, digest string) ([]byte, error) {
	b, e := storage(ctx, "/object/sign/j2me/"+key, []byte(`{"expiresIn":30}`))
	var result struct{ SignedURL string }
	if e != nil || json.Unmarshal(b, &result) != nil {
		return nil, invalid
	}
	u, e := url.Parse(result.SignedURL)
	if e != nil || u.IsAbs() || u.Host != "" || u.Path != "/object/sign/j2me/"+key || u.Query().Get("token") == "" {
		return nil, invalid
	}
	data, e := storage(ctx, result.SignedURL, nil)
	if e != nil || hashGame(data) != digest {
		return nil, invalid
	}
	return data, nil
}

type gamePackage struct {
	Name     string
	Jar, Jad []byte
	Version  string
}

func inspectArchive(ctx context.Context, p gamePackage) (gamePackage, error) {
	raw, e := json.Marshal(p)
	if e != nil {
		return p, e
	}
	args := append([]string{"run", "--rm", "--pull=never", "-i"}, containerLimits()...)
	args = append(args, "--entrypoint", "/opt/jarcheck", emulatorImage)
	c, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, "docker", args...)
	cmd.Stdin = bytes.NewReader(raw)
	b, e := cmd.Output()
	if e != nil {
		return p, invalid
	}
	var out gamePackage
	e = json.Unmarshal(b, &out)
	return out, e
}

var threat = errors.New("threat detected")

func antivirus(ctx context.Context, b []byte) error {
	conn, e := (&net.Dialer{}).DialContext(ctx, "unix", os.Getenv("J2ME_CLAMD_SOCKET"))
	if e != nil {
		return e
	}
	defer conn.Close()
	if e = conn.SetDeadline(time.Now().Add(6 * time.Second)); e != nil {
		return e
	}
	if _, e = conn.Write([]byte("zINSTREAM\x00")); e != nil {
		return e
	}
	for len(b) > 0 {
		n := min(32768, len(b))
		if e = binary.Write(conn, binary.BigEndian, uint32(n)); e != nil {
			return e
		}
		if _, e = conn.Write(b[:n]); e != nil {
			return e
		}
		b = b[n:]
	}
	if e = binary.Write(conn, binary.BigEndian, uint32(0)); e != nil {
		return e
	}
	msg, e := bufio.NewReader(io.LimitReader(conn, 1024)).ReadString(0)
	if e == nil && strings.HasSuffix(msg, " FOUND\x00") {
		return threat
	}
	if e != nil || msg != "stream: OK\x00" {
		return invalid
	}
	return nil
}
func sandboxGame(ctx context.Context, jar []byte) error {
	if !emulatorEnabled || !runtimeReady(ctx) {
		return invalid
	}
	name := "zeta-check-" + rand.Text()
	defer stopContainer(name)
	args := append([]string{"run", "-d", "--name", name, "--log-driver", "none", "--tmpfs", "/rms:rw,noexec,nosuid,size=8m,uid=10001,gid=10001"}, containerLimits()...)
	if docker(ctx, nil, append(args, emulatorImage)...) != nil || docker(ctx, jar, "exec", "-i", name, "sh", "-c", "cat >/tmp/upload && mv /tmp/upload /tmp/game.jar") != nil {
		return invalid
	}
	return docker(ctx, nil, "exec", name, "sh", "-c", "sleep 5; test \"$(cat /proc/1/comm)\" = java && socat -T1 - TCP:127.0.0.1:5900 </dev/null")
}
