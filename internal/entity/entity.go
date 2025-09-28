package entity

type FileInfo struct {
	URLFile    string
	Filename   string
	StatusFile string
}

const (
	StatusPending = "pending"
	StatusLoading = "loading"
	StatusDone    = "done"
	StatusError   = "error"
)
