package version

import "fmt"

var (
	// Version diisi saat build melalui -ldflags (contoh: v1.0.0).
	Version = "dev"
	// Commit diisi saat build melalui -ldflags (short git SHA).
	Commit = "none"
	// BuildDate diisi saat build melalui -ldflags (UTC RFC3339).
	BuildDate = "unknown"
)

// Info menyimpan metadata versi aplikasi yang ditanamkan saat kompilasi.
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"buildDate"`
}

// Get mengembalikan metadata versi aktif dengan nilai fallback yang aman.
func Get() Info {
	v := Version
	if v == "" {
		v = "dev"
	}
	c := Commit
	if c == "" {
		c = "none"
	}
	b := BuildDate
	if b == "" {
		b = "unknown"
	}
	return Info{
		Version:   v,
		Commit:    c,
		BuildDate: b,
	}
}

// String memformat metadata versi untuk output CLI.
func (i Info) String() string {
	return fmt.Sprintf("tera-print-file-sharing %s (commit: %s, built: %s)", i.Version, i.Commit, i.BuildDate)
}
