package main

import (
	"crypto/tls"
	"crypto/x509"
	"gopkg.in/ini.v1"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestEC2Emulator(t *testing.T) {
	if os.Getenv("ZETA_EMULATOR") != "1" {
		t.Skip("run scripts/test-aws.sh")
	}
	path := os.Getenv("AWS_SHARED_CREDENTIALS_FILE")
	if path != os.Getenv("HOME")+"/.aws/emulator/9297/emulator_credentials" {
		t.Fatal("expected ephemeral emulator identity")
	}
	file, e := ini.Load(path)
	if e != nil {
		t.Fatal("missing emulator identity")
	}
	section := file.Section("default")
	c := config{Region: "us-east-1", Key: section.Key("aws_access_key_id").String(), Secret: section.Key("aws_secret_access_key").String()}
	if c.Key == "" || c.Secret == "" {
		t.Fatal("empty emulator identity")
	}
	ca, e := os.ReadFile(os.Getenv("AWS_CA_BUNDLE"))
	pool := x509.NewCertPool()
	if e != nil || !pool.AppendCertsFromPEM(ca) {
		t.Fatal("missing emulator CA")
	}
	h := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}, CheckRedirect: client.CheckRedirect}
	defer h.CloseIdleConnections()
	m, e := countEC2(t.Context(), h, "https://127.0.0.1:9297/", c)
	if e != nil || m["used"] != 0 {
		t.Fatal("unexpected DescribeInstances result")
	}
}
