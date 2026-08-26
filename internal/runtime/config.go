package runtime

import "os"

type Config struct {
	Address     string
	JournalPath string
}

func ConfigFromEnv() Config {
	address := os.Getenv("COPPERREFINE_ADDR")
	if address == "" {
		address = ":21255"
	}
	journal := os.Getenv("COPPERREFINE_JOURNAL")
	if journal == "" {
		journal = "events.jsonl"
	}
	return Config{Address: address, JournalPath: journal}
}
func (c Config) Valid() bool { return c.Address != "" && c.JournalPath != "" }
