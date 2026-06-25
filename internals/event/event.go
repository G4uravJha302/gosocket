package event

import "github.com/G4uravJha302/gosock/internals/client"

type Events struct {
	handlers map[string]handler
}

type handler func(*client.Client, []byte)

func (e *Events) On(name string, event handler) {
	e.handlers[name] = event
}

func (e *Events) emit(name string, event handler) {

}
