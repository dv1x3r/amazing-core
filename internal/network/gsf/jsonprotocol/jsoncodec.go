package jsonprotocol

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/serviceclass"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/syncmessagetype"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/usermessagetype"
)

const (
	// maxMessageSize limits the size of a message the server reads.
	maxMessageSize = 64 << 10

	// maxMessageType is above every number in usermessagetype and syncmessagetype.
	maxMessageType = 1000
)

// request is a message from the client, e.g. {"service":"USER_SERVER","type":"GET_TIERS","id":5,"body":{}}
type request struct {
	Service string          `json:"service"`
	Type    string          `json:"type"`
	ID      int32           `json:"id"` // zero in a notify, it has no response
	Body    json.RawMessage `json:"body"`
}

// response is a message to the client: the response with the ID of its request, or a notify without an ID.
type response struct {
	Service   string           `json:"service"`
	Type      string           `json:"type"`
	ID        int32            `json:"id,omitempty"`
	AppCode   string           `json:"appCode,omitempty"` // only in an error
	AppString string           `json:"appString,omitempty"`
	Body      gsf.Serializable `json:"body"`
}

// JSONCodec has the message types by name, because the client sends names instead of numbers.
type JSONCodec struct {
	userTypes map[string]int32
	syncTypes map[string]int32
}

func NewJSONCodec() *JSONCodec {
	codec := &JSONCodec{
		userTypes: map[string]int32{},
		syncTypes: map[string]int32{},
	}
	for msgType := range int32(maxMessageType) {
		codec.userTypes[usermessagetype.UserMessageType(msgType).String()] = msgType
		codec.syncTypes[syncmessagetype.SyncMessageType(msgType).String()] = msgType
	}
	return codec
}

// ReadMessage reads one line.
func (codec *JSONCodec) ReadMessage(stream *bufio.Reader) ([]byte, error) {
	var data []byte
	for {
		// A long line comes in parts of the buffer size.
		part, err := stream.ReadSlice('\n')
		data = append(data, part...)
		if len(data) > maxMessageSize {
			return nil, fmt.Errorf("message size is over %d", maxMessageSize)
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return data, err
		}
	}
}

func (codec *JSONCodec) Decode(data []byte) (*gsf.Header, gsf.BodyReader, error) {
	var req request
	if err := json.Unmarshal(data, &req); err != nil {
		return nil, nil, err
	}

	header := &gsf.Header{RequestID: req.ID}
	if req.ID == 0 {
		header.Flags = gsf.FlagNotify
	}

	var ok bool
	switch req.Service {
	case serviceclass.USER_SERVER.String():
		header.SvcClass = int32(serviceclass.USER_SERVER)
		header.MsgType, ok = codec.userTypes[req.Type]
	case serviceclass.SYNC_SERVER.String():
		header.SvcClass = int32(serviceclass.SYNC_SERVER)
		header.MsgType, ok = codec.syncTypes[req.Type]
	}
	if !ok {
		return nil, nil, fmt.Errorf("unknown message %q of %q", req.Type, req.Service)
	}

	return header, bodyReader(req.Body), nil
}

func (codec *JSONCodec) Encode(_ gsf.Platform, header *gsf.Header, body gsf.Serializable) ([]byte, error) {
	res := response{
		Service: header.ServiceClassText(),
		Type:    header.MessageTypeText(),
		ID:      header.RequestID,
		Body:    body,
	}
	if header.AppCode != 0 {
		res.AppCode = header.AppCodeText()
		res.AppString = header.AppString
	}
	return json.Marshal(res)
}

// bodyReader is the JSON of the message body.
type bodyReader []byte

// ReadObject panics when the body is not correct, like the reader of bitprotocol.
func (body bodyReader) ReadObject(value gsf.Deserializable) bool {
	if len(body) == 0 {
		return false
	}
	if err := json.Unmarshal(body, value); err != nil {
		panic(err)
	}
	return true
}
