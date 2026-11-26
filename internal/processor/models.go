package processor
import "time"
type Job struct {
	ID        string
	FilePath  string	
}

type Result struct {
	JobID       string
	FileName string
	Size     int64
	SHA256   string
	ProcessedAt time.Time
	Error    string
}	