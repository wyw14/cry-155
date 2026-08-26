package rectifier

import (
	"encoding/binary"
	"fmt"
	"io"
)

type Frame struct {
	CellID uint16
	Epoch  uint32
	Amps   uint16
}

func EncodeFrame(frame Frame) []byte {
	data := make([]byte, 8)
	binary.BigEndian.PutUint16(data[0:2], frame.CellID)
	binary.BigEndian.PutUint32(data[2:6], frame.Epoch)
	binary.BigEndian.PutUint16(data[6:8], frame.Amps)
	return data
}
func DecodeFrame(data []byte) (Frame, error) {
	if len(data) != 8 {
		return Frame{}, fmt.Errorf("invalid rectifier frame length")
	}
	return Frame{CellID: binary.BigEndian.Uint16(data[0:2]), Epoch: binary.BigEndian.Uint32(data[2:6]), Amps: binary.BigEndian.Uint16(data[6:8])}, nil
}
func ReadFrames(reader io.Reader) ([]Frame, error) {
	buffer := make([]byte, 0, 32)
	chunk := make([]byte, 5)
	result := make([]Frame, 0, 8)
	for {
		n, err := reader.Read(chunk)
		if n > 0 {
			buffer = append(buffer, chunk[:n]...)
			for len(buffer) >= 8 {
				frame, decodeErr := DecodeFrame(buffer[:8])
				if decodeErr != nil {
					return nil, decodeErr
				}
				result = append(result, frame)
				buffer = buffer[8:]
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	if len(buffer) != 0 {
		return nil, fmt.Errorf("partial rectifier frame")
	}
	return result, nil
}
