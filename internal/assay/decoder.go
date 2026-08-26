package assay

import (
	"encoding/csv"
	"fmt"
	"github.com/google/uuid"
	"github.com/wyw14/cry-155/internal/model"
	"io"
	"strconv"
	"time"
)

var reusedRaw []byte

type Decoder struct {
	reader      *csv.Reader
	calibration *Calibration
}

func NewDecoder(input io.Reader, calibration *Calibration) *Decoder {
	reader := csv.NewReader(input)
	reader.ReuseRecord = true
	return &Decoder{reader: reader, calibration: calibration}
}

func (d *Decoder) Decode() (model.Sample, error) {
	record, err := d.reader.Read()
	if err != nil {
		return model.Sample{}, err
	}
	if len(record) < 3 {
		return model.Sample{}, fmt.Errorf("sample record requires three fields")
	}
	cell, err := strconv.Atoi(record[0])
	if err != nil {
		return model.Sample{}, err
	}
	copper, err := strconv.ParseFloat(record[1], 64)
	if err != nil {
		return model.Sample{}, err
	}
	acid, err := strconv.ParseFloat(record[2], 64)
	if err != nil {
		return model.Sample{}, err
	}
	reusedRaw = append(reusedRaw[:0], record[1]...); raw := reusedRaw
	if d.calibration != nil {
		copper = d.calibration.Apply(copper)
	}
	return model.Sample{ID: uuid.New(), CellID: cell, Copper: copper, Acid: acid, RecordedAt: time.Now().UTC(), Raw: raw}, nil
}

func (d *Decoder) DecodeMany(limit int) ([]model.Sample, error) {
	samples := make([]model.Sample, 0, limit)
	for len(samples) < limit {
		sample, err := d.Decode()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		samples = append(samples, sample)
	}
	return samples, nil
}
