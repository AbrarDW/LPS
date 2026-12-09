package api

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/abrardw/lps/internal/docker"
)

func TestCleanDataPath(t *testing.T) {
	for in, want := range map[string]string{"": "", "  ": "", "/data": "/data", "/app/uploads/": "/app/uploads", "/var/lib/../data": "/var/data"} {
		if got, err := cleanDataPath(in); err != nil || got != want {
			t.Errorf("cleanDataPath(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"data", "/", "/etc", "/usr/", "/proc/..", "/a:b", "/a,b", "/a\nb"} {
		if _, err := cleanDataPath(in); err == nil {
			t.Errorf("cleanDataPath(%q) should fail", in)
		}
	}
}

func (f *fakeEngine) lastAppSpec() docker.AppSpec {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.appSpecs[len(f.appSpecs)-1]
}

func (f *fakeEngine) appSpecCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.appSpecs)
}

func (f *fakeEngine) hasVolume(name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.volumes[name]
}

func TestAppPersistentFolder(t *testing.T) {
	h := setup(t)
	h.login()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM nginx:alpine\n"), 0o644)

	if code := h.do("POST", "/api/apps", createAppReq{Name: "db", SourcePath: dir, ContainerPort: 80, DataPath: "/etc"}, nil); code != 400 {
		t.Fatalf("system folder: %d", code)
	}
	var a appView
	if code := h.do("POST", "/api/apps", createAppReq{Name: "db", SourcePath: dir, ContainerPort: 80, DataPath: "/data/"}, &a); code != 202 {
		t.Fatalf("create: %d", code)
	}
	vol := docker.AppVolumeName("db")
	if a.DataPath != "/data" || a.DataVolume != vol {
		t.Fatalf("view = %q %q", a.DataPath, a.DataVolume)
	}
	path := fmt.Sprintf("/api/apps/%d", a.ID)
	idle := func() bool {
		var g appView
		h.do("GET", path, nil, &g)
		return !g.Deploying && g.State == docker.StateRunning
	}
	waitFor(t, idle)
	if s := h.eng.lastAppSpec(); s.DataPath != "/data" || !h.eng.hasVolume(vol) {
		t.Fatalf("spec = %+v", s)
	}

	// A redeploy mounts the same folder again.
	h.do("POST", path+"/deploy", nil, nil)
	waitFor(t, func() bool { return h.eng.appSpecCount() == 2 && idle() })
	if s := h.eng.lastAppSpec(); s.DataPath != "/data" {
		t.Fatalf("redeploy spec = %+v", s)
	}

	// Moving the folder redeploys with the new path.
	var got appView
	if code := h.do("PUT", path+"/storage", map[string]string{"dataPath": "/var/lib/app"}, &got); code != 200 || got.DataPath != "/var/lib/app" {
		t.Fatalf("move: %d %q", code, got.DataPath)
	}
	waitFor(t, func() bool { return h.eng.appSpecCount() == 3 && idle() })
	if s := h.eng.lastAppSpec(); s.DataPath != "/var/lib/app" {
		t.Fatalf("moved spec = %+v", s)
	}

	// Turning it off keeps the volume.
	got = appView{}
	if code := h.do("PUT", path+"/storage", map[string]string{"dataPath": ""}, &got); code != 200 || got.DataPath != "" || got.DataVolume != "" {
		t.Fatalf("off: %d %+v", code, got)
	}
	waitFor(t, func() bool { return h.eng.appSpecCount() == 4 && idle() })
	if s := h.eng.lastAppSpec(); s.DataPath != "" || !h.eng.hasVolume(vol) {
		t.Fatalf("off spec = %+v, volume %v", s, h.eng.hasVolume(vol))
	}

	// Deleting the app removes the volume, even with the folder off.
	if code := h.do("DELETE", path, nil, nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if h.eng.hasVolume(vol) {
		t.Fatal("volume not removed")
	}
}

func TestAppDeleteKeepData(t *testing.T) {
	h := setup(t)
	h.login()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM nginx:alpine\n"), 0o644)
	var a appView
	h.do("POST", "/api/apps", createAppReq{Name: "blog", SourcePath: dir, ContainerPort: 80, DataPath: "/data"}, &a)
	path := fmt.Sprintf("/api/apps/%d", a.ID)
	waitFor(t, func() bool { var g appView; h.do("GET", path, nil, &g); return !g.Deploying })
	if code := h.do("DELETE", path+"?keepData=true", nil, nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if !h.eng.hasVolume(docker.AppVolumeName("blog")) {
		t.Fatal("volume removed despite keepData")
	}
}

func TestAppPersistentFolderNotInVPS(t *testing.T) {
	h := setup(t)
	h.login()
	req := createAppReq{Name: "web", VPSID: 1, SourceKind: "vps", VPSPath: "~/web", StartCmd: "x", ContainerPort: 3000, DataPath: "/data"}
	if err := req.validate(); err == nil {
		t.Fatal("expected an error for a VPS app with a persistent folder")
	}
}
