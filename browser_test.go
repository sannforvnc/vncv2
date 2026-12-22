package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Test-only auth fixture. The built SPA still uses the Supabase client and
// the normal API, with mockAPI handling server-side identity verification.
func browserFlow(t *testing.T, actor string, touch bool) {
	t.Helper()
	h := http.NewServeMux()
	h.HandleFunc("/api/", api)
	// Like the production TLS terminator, only for the loopback SSH echo fixture.
	h.HandleFunc("/api/console", func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("X-Forwarded-Proto", "https")
		api(w, r)
	})
	h.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		reply(w, M{"key": "public-fixture", "url": "http://" + r.Host}, nil)
	})
	session := func(w http.ResponseWriter, token string) {
		json.NewEncoder(w).Encode(M{"access_token": token, "refresh_token": "fixture", "token_type": "bearer", "expires_in": 3600, "user": M{"id": actor, "email": "test@example.test"}})
	}
	h.HandleFunc("/auth/v1/factors/authenticator/challenge", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(M{"id": "first", "type": "totp"})
	})
	h.HandleFunc("/auth/v1/factors/authenticator/verify", func(w http.ResponseWriter, r *http.Request) {
		var data map[string]string
		if json.NewDecoder(r.Body).Decode(&data) != nil || data["code"] != "123456" || data["challenge_id"] != "first" {
			http.Error(w, "fixture mismatch", 400)
			return
		}
		session(w, testSession("aal2"))
	})
	h.HandleFunc("/auth/v1/token", func(w http.ResponseWriter, r *http.Request) {
		if actor == buyer {
			session(w, testSession("aal1"))
			return
		}
		session(w, actor)
	})
	h.Handle("/", http.FileServer(http.Dir("dist")))
	s := httptest.NewServer(h)
	defer s.Close()
	run := func(args ...string) string {
		t.Helper()
		out, e := exec.CommandContext(t.Context(), "coderabbit-agent-browser", args...).CombinedOutput()
		if e != nil {
			t.Fatalf("browser %s: %s", args[0], out)
		}
		return string(out)
	}
	run("open", s.URL)
	run("wait", "article")
	run("click", ".login")
	run("wait", "input[name=email]")
	run("fill", "input[name=email]", "test@example.test")
	run("fill", "input[name=password]", "fixture-only")
	run("click", "form .primary")
	wait := func(txt string) { t.Helper(); t.Log("waiting", txt); run("wait", "--text", txt) }
	click := func(txt string) { t.Helper(); run("find", "role", "button", "click", "--name", txt, "--exact") }
	if actor == buyer {
		wait("Verifikasi kode")
		run("fill", "input[name=code]", "123456")
		click("Verifikasi kode")
		wait("Rp19.000")
	} else {
		wait("Dashboard")
		run("click", ".login")
	}
	if actor == buyer {
		wait("Rp19.000")
		if touch {
			click("Buka emulator")
			wait("Game Library")
			wait("Probe · 1.0.0")
			if !strings.Contains(run("eval", "document.querySelectorAll('input[type=file]').length"), "0") {
				t.Fatal("customer upload field")
			}
			wait("Hubungkan ulang")
			click("Hubungkan ulang")
			wait("Terhubung")
			run("wait", ".screen canvas")
			run("wait", "900")
			const pixel = `document.querySelector(".screen canvas").getContext("2d").getImageData(40,90,1,1).data.slice(0,3).join(",")`
			color := func() string { return run("eval", pixel) }
			before := color()
			t.Log("MIDlet idle", before)
			press := func(label, event string, id int) {
				run("eval", fmt.Sprintf(`Array.from(document.querySelectorAll(".pads button")).find(b=>b.innerText===%q).dispatchEvent(new PointerEvent(%q,{bubbles:true,pointerId:%d,pointerType:"touch"}))`, label, event, id))
			}
			press("OK", "pointerdown", 1)
			run("wait", "350")
			down := color()
			press("OK", "pointerup", 1)
			run("wait", "350")
			after := color()
			if down == before || after != before {
				t.Fatalf("no game response: idle %s down %s released %s", before, down, after)
			}
			press("OK", "pointerdown", 2)
			press("↑", "pointerdown", 3)
			press("↑", "pointercancel", 3)
			run("wait", "350")
			if color() != before {
				t.Fatal("cancel did not release")
			}
			press("OK", "pointerdown", 4)
			run("eval", "window.dispatchEvent(new Event('blur'))")
			run("wait", "350")
			if color() != before {
				t.Fatal("blur did not release")
			}
			click("Kembali ke pesanan")
			wait("Invoice #1")
		}
		if !touch {
			if os.Getenv("ZETA_PROBE") == "" {
				wait("Buka kode uji sekali")
				run("eval", "window.confirm=()=>true")
				click("Buka kode uji sekali")
				wait("TEST-browser")
				click("Tutup kode")
				wait("Kode uji sudah dibuka")
			}
			click("Konsol SSH")
			wait("Hubungkan SSH")
			run("fill", "input[name=ssh]", "fixture-only")
			click("Hubungkan SSH")
			wait("SSH terhubung")
			click("Tab baru")
			wait("SSH 2")
			click("Tutup tab")
			click("Putuskan SSH")
			wait("Koneksi berakhir")
			click("Kembali ke pesanan")
			wait("Invoice #1")
		}
		click("Invoice #1")
		wait("Rp21.600")
		click("Kembali")
		click("Tiket")
		wait("Answered")
		click("Saldo")
		wait("Top up QRIS sandbox")
		click("Notifikasi")
		wait("Refund dikreditkan")
	} else {
		click("Admin Control Center")
		wait("Tambah produk")
		if os.Getenv("ZETA_PROBE") == "" {
			click("Pesanan")
			wait("Kirim kode uji")
			run("fill", "input[name=code]", "TEST-browser")
			click("Kirim kode uji")
			wait("Pengiriman: ready")
		}
		click("Integrasi")
		wait("Checkout sandbox baru")
		wait("Environment & Integrations")
		wait("Supabase Auth")
		click("Uji koneksi")
		wait("Uji koneksi berhasil")
		click("J2ME · Game Library")
		wait("Unggah game atau versi baru")
		click("Provider")
		wait("DigitalOcean:a")
		click("Alokasi")
		wait("Perbarui alokasi")
		run("wait", "details summary")
		run("eval", "document.querySelectorAll('details').forEach(d=>d.open=true)")
		click("Uji reservasi 5 menit")
		wait("Lepas reservasi")
		click("Lepas reservasi")
		wait("Uji reservasi 5 menit")
		click("Dukungan")
		wait("Answered")
		click("Analitik sandbox")
		wait("Kontribusi")
		click("Laba transaksi")
		wait("Ekspor laporan JSON")
		wait("Bersih Rp5.500")
		click("Antrean email")
		wait("Diterima API")
		click("Kesehatan")
		wait("Webhook terakhir")
		click("Harga massal")
		wait("Pratinjau harga")
		run("fill", "input[name=percent]", "10")
		click("Pratinjau harga")
		wait("Rp27.500")
		click("Aturan referral")
		wait("Simpan aturan")
		click("Domain")
		wait("console.zeetasi.cloud")
	}
	if !strings.Contains(run("eval", "document.documentElement.scrollWidth<=innerWidth"), "true") {
		t.Fatal("viewport overflow")
	}
	run("eval", "localStorage.clear()")
}
