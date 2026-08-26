package runtime

import (
	"fmt"
	"net/http"
)

func Probe(client *http.Client, address string) error {
	response, err := client.Get(fmt.Sprintf("http://%s/healthz", address))
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("health status %d", response.StatusCode)
	}
	return nil
}
func PagePaths() []string {
	return []string{"/cells.html", "/electrolyte.html", "/harvest.html", "/incidents.html"}
}
