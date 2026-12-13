package credential

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		name, raw, want string
		wantErr         bool
	}{
		{
			name: "v1 with tracking cookies",
			raw:  "_MHYUUID=x; ltoken=tok; ltuid=1; mi18nLang=ja-jp; DEVICEFP=y",
			want: "ltoken=tok; ltuid=1",
		},
		{
			name: "v1 and v2 mixed, reordered",
			raw:  "ltmid_v2=mid ; ltuid_v2=1;ltoken=tok; ltuid=1; account_id_v2=1",
			want: "ltoken=tok; ltuid=1; ltuid_v2=1; ltmid_v2=mid",
		},
		{
			name: "v2 only",
			raw:  "ltoken_v2=v2_tok; ltmid_v2=mid",
			want: "ltoken_v2=v2_tok; ltmid_v2=mid",
		},
		{name: "no token", raw: "ltuid=1; mi18nLang=ja-jp", wantErr: true},
		{name: "empty", raw: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Normalize(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Errorf("err = nil, want an error (got %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFileStore(t *testing.T) {
	ctx := context.Background()
	s := FileStore{Path: filepath.Join(t.TempDir(), "apcheck", "cookie")}

	if _, err := s.Load(ctx); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Load before Save: err = %v, want ErrNotFound", err)
	}
	if err := s.Save(ctx, "ltoken=a; ltuid=1"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("perm = %o, want 600", perm)
	}
	got, err := s.Load(ctx)
	if err != nil || got != "ltoken=a; ltuid=1" {
		t.Errorf("Load = %q, %v", got, err)
	}
	if err := s.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx); err != nil {
		t.Errorf("second Delete: %v", err)
	}
}

func TestLoadPrefersEnvThenFile(t *testing.T) {
	ctx := context.Background()
	file := FileStore{Path: filepath.Join(t.TempDir(), "cookie")}
	if err := file.Save(ctx, "ltoken=file; ltuid=1"); err != nil {
		t.Fatal(err)
	}

	t.Setenv(EnvVar, "ltoken=env; ltuid=1")
	if cookie, source, err := Load(ctx, file); err != nil || source != "env" || cookie != "ltoken=env; ltuid=1" {
		t.Errorf("with env: %q, %q, %v", cookie, source, err)
	}

	t.Setenv(EnvVar, "")
	if cookie, source, err := Load(ctx, file); err != nil || source != "file" || cookie != "ltoken=file; ltuid=1" {
		t.Errorf("with file: %q, %q, %v", cookie, source, err)
	}
}
