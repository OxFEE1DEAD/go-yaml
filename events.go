// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"io"

	"go.yaml.in/yaml/v4/internal/libyaml"
)

type (
	Event     = libyaml.Event
	EventType = libyaml.EventType
)

const (
	StreamStartEvent   = libyaml.STREAM_START_EVENT
	StreamEndEvent     = libyaml.STREAM_END_EVENT
	DocumentStartEvent = libyaml.DOCUMENT_START_EVENT
	DocumentEndEvent   = libyaml.DOCUMENT_END_EVENT
	MappingStartEvent  = libyaml.MAPPING_START_EVENT
	MappingEndEvent    = libyaml.MAPPING_END_EVENT
	SequenceStartEvent = libyaml.SEQUENCE_START_EVENT
	SequenceEndEvent   = libyaml.SEQUENCE_END_EVENT
	ScalarEvent        = libyaml.SCALAR_EVENT
	AliasEvent         = libyaml.ALIAS_EVENT
	TailCommentEvent   = libyaml.TAIL_COMMENT_EVENT
)

type EventDecoder struct {
	parser libyaml.Parser
}

func NewEventDecoder(r io.Reader) *EventDecoder {
	d := &EventDecoder{parser: libyaml.NewParser()}
	d.parser.SetInputReader(r)
	return d
}

func (d *EventDecoder) Decode(event *Event) error {
	return d.parser.Parse(event)
}

type EventEncoder struct {
	emitter libyaml.Emitter
}

func NewEventEncoder(w io.Writer) *EventEncoder {
	e := &EventEncoder{emitter: libyaml.NewEmitter()}
	e.emitter.SetOutputWriter(w)
	return e
}

func (e *EventEncoder) Encode(event *Event) error {
	return e.emitter.Emit(event)
}
