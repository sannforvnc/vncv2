// Runs inside the offline scanner container only.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Package struct {
	Name     string
	Jar, Jad []byte
	Version  string
}

func require(ok bool) {
	if !ok {
		panic("invalid package")
	}
}
func unpack(b []byte, maxFiles, maxBytes int) map[string][]byte {
	require(bytes.HasPrefix(b, []byte("PK\x03\x04")))
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	require(e == nil && len(z.File) > 0 && len(z.File) <= maxFiles)
	out := map[string][]byte{}
	seen := map[string]bool{}
	for _, f := range z.File {
		n := strings.TrimSuffix(f.Name, "/")
		lower := strings.ToLower(n)
		require(fs.ValidPath(n) && n != "." && utf8.ValidString(n) && !strings.ContainsAny(n, "\\:\x00\r\n") && !seen[lower] && strings.Count(n, "/") < 24 && f.Flags&1 == 0)
		seen[lower] = true
		if f.Mode().IsDir() {
			require(f.UncompressedSize64 == 0)
			continue
		}
		require(f.Mode().IsRegular() && f.UncompressedSize64 <= uint64(maxBytes) && f.UncompressedSize64 <= 100*f.CompressedSize64+1024)
		r, err := f.Open()
		require(err == nil)
		data, err := io.ReadAll(io.LimitReader(r, int64(f.UncompressedSize64)+1))
		r.Close()
		require(err == nil && uint64(len(data)) == f.UncompressedSize64)
		maxBytes -= len(data)
		out[n] = data
	}
	return out
}
func fields(b []byte) map[string]string {
	require(len(b) > 0 && len(b) <= 65536 && utf8.Valid(b) && !bytes.ContainsRune(b, 0))
	out := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n ", ""), "\n") {
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		require(ok && out[k] == "")
		out[k] = strings.TrimSpace(v)
	}
	return out
}
func inspect(p Package) Package {
	if strings.ToLower(path.Ext(p.Name)) == ".zip" {
		require(len(p.Jad) == 0)
		files := unpack(p.Jar, 2, (4<<20)+65536)
		p.Jar = nil
		for n, b := range files {
			require(path.Base(n) == n && len(b) > 0)
			switch strings.ToLower(path.Ext(n)) {
			case ".jar":
				require(p.Jar == nil)
				p.Jar = b
				p.Name = n
			case ".jad":
				require(p.Jad == nil)
				p.Jad = b
			default:
				require(false)
			}
		}
	}
	require(strings.ToLower(path.Ext(p.Name)) == ".jar" && len(p.Jar) <= 4<<20)
	files := unpack(p.Jar, 2000, 32<<20)
	for n, data := range files {
		for _, prefix := range []string{"PK\x03\x04", "MZ", "\x7fELF", "#!", "\x1f\x8b", "Rar!", "7z\xbc\xaf"} {
			require(!bytes.HasPrefix(data, []byte(prefix)))
		}
		switch strings.ToLower(path.Ext(n)) {
		case ".class":
			require(len(data) >= 10 && bytes.Equal(data[:4], []byte{202, 254, 186, 190}) && data[6] == 0 && data[7] <= 52)
		case ".mf", ".png", ".jpg", ".jpeg", ".gif", ".txt", ".mid", ".midi", ".wav", ".amr", ".dat", ".bin", ".properties", ".xml", ".bmp", ".mp3":
		default:
			require(false)
		}
	}
	m := fields(files["META-INF/MANIFEST.MF"])
	parts := strings.Split(m["MIDlet-1"], ",")
	require(len(parts) == 3 && len(files[strings.ReplaceAll(strings.TrimSpace(parts[2]), ".", "/")+".class"]) > 0)
	for _, k := range []string{"MIDlet-Name", "MIDlet-Vendor", "MIDlet-Version"} {
		require(m[k] != "")
	}
	require(m["MIDlet-Version"] == p.Version && strings.HasPrefix(m["MicroEdition-Profile"], "MIDP-") && strings.HasPrefix(m["MicroEdition-Configuration"], "CLDC-"))
	if p.Jad != nil {
		j := fields(p.Jad)
		require(j["MIDlet-Jar-URL"] == p.Name && j["MIDlet-Jar-Size"] == strconv.Itoa(len(p.Jar)))
		for _, k := range []string{"MIDlet-Name", "MIDlet-Vendor", "MIDlet-Version"} {
			require(m[k] == j[k])
		}
		for k, v := range j {
			if x, ok := m[k]; ok {
				require(v == x)
			}
		}
	}
	return p
}
func main() {
	defer func() {
		if recover() != nil {
			os.Exit(42)
		}
	}()
	var p Package
	require(json.NewDecoder(os.Stdin).Decode(&p) == nil)
	require(json.NewEncoder(os.Stdout).Encode(inspect(p)) == nil)
}
