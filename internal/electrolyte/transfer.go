package electrolyte

import (
	"fmt"
	"github.com/wyw14/cry-155/internal/model"
	"io"
)

func WriteProof(writer io.Writer, proof []byte) error {
	written, err := writer.Write(proof)
	if err != nil {
		return err
	}
	if written != len(proof) {
		return io.ErrShortWrite
	}
	return nil
}
func Transfer(router *Router, writer io.Writer, source, target int, composition []byte) error {
	if source == target {
		return fmt.Errorf("source and target cells must differ")
	}
	if err := router.Switch(target, "transfer"); err != nil {
		return err
	}
	if err := WriteProof(writer, composition); err != nil {
		return fmt.Errorf("composition proof: %w", err)
	}
	return router.Switch(source, "idle")
}
func TransferEvent(source, target int) model.Event {
	return model.Event{Kind: "transfer_complete", Payload: []byte(fmt.Sprintf("%d>%d", source, target))}
}
