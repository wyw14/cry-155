package journal

import (
	"bufio"
	"fmt"
	"github.com/wyw14/cry-155/internal/model"
	"io"
	"strconv"
	"strings"
)

func ReadCurrentTrace(reader io.Reader) ([]model.CurrentPoint, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 1024), 2*1024*1024)
	points := make([]model.CurrentPoint, 0, 32)
	for scanner.Scan() {
		for _, field := range strings.Split(scanner.Text(), ",") {
			if field == "" {
				continue
			}
			amps, err := strconv.ParseFloat(field, 64)
			if err != nil {
				return nil, err
			}
			points = append(points, model.CurrentPoint{Amps: amps})
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("trace read: %w", err)
	}
	return points, nil
}
