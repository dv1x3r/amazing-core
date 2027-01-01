package jsonprotocol_test

import (
	"bufio"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/jsonprotocol"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/messages"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/appcode"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/serviceclass"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/usermessagetype"
)

func TestJSONCodec(t *testing.T) {
	codec := jsonprotocol.NewJSONCodec()

	t.Run("ReadMessage", func(t *testing.T) {
		// Longer than the buffer of the reader.
		line := strings.Repeat("a", 10_000) + "\n"
		stream := bufio.NewReader(strings.NewReader(line + "b\n" + strings.Repeat("c", 100_000) + "\n"))
		for _, want := range []string{line, "b\n"} {
			if data, err := codec.ReadMessage(stream); err != nil || string(data) != want {
				t.Errorf("got %d bytes, %v, want %d", len(data), err, len(want))
			}
		}
		if _, err := codec.ReadMessage(stream); err == nil {
			t.Error("want an error for a message over the limit")
		}
	})

	t.Run("Decode", func(t *testing.T) {
		line := `{"service":"USER_SERVER","type":"LOGIN","id":7,"body":{"LoginID":"petal","Password":"secret"}}` + "\n"
		data, err := codec.ReadMessage(bufio.NewReader(strings.NewReader(line)))
		if err != nil {
			t.Fatal(err)
		}
		header, body, err := codec.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if header.SvcClass != int32(serviceclass.USER_SERVER) || header.MsgType != int32(usermessagetype.LOGIN) || header.RequestID != 7 || header.IsNotify() {
			t.Errorf("wrong header: %+v", header)
		}
		req := &messages.LoginRequest{}
		if !body.ReadObject(req) || req.LoginID != "petal" || string(req.Password) != "secret" {
			t.Errorf("wrong body: %+v", req)
		}

		// The logs print the request as JSON.
		logged, err := json.Marshal(req)
		if err != nil || strings.Contains(string(logged), "secret") {
			t.Errorf("the password is in the logs: %s, %v", logged, err)
		}
	})

	t.Run("Decode notify", func(t *testing.T) {
		header, _, err := codec.Decode([]byte(`{"service":"SYNC_SERVER","type":"MOVE_PLAYER","body":{}}`))
		if err != nil || !header.IsNotify() {
			t.Errorf("want a notify, got %+v, %v", header, err)
		}
	})

	t.Run("Decode unknown", func(t *testing.T) {
		if _, _, err := codec.Decode([]byte(`{"service":"USER_SERVER","type":"NO_SUCH_MESSAGE"}`)); err == nil {
			t.Error("want an error")
		}
	})

	t.Run("Encode error", func(t *testing.T) {
		header := &gsf.Header{
			SvcClass:  int32(serviceclass.USER_SERVER),
			MsgType:   int32(usermessagetype.LOGIN),
			RequestID: 7,
			AppCode:   int32(appcode.AUTH),
			AppString: "invalid credentials",
		}
		data, err := codec.Encode(gsf.PlatformUnity3, header, nil)
		want := `{"service":"USER_SERVER","type":"LOGIN","id":7,"appCode":"AUTH","appString":"invalid credentials","body":null}`
		if err != nil || string(data) != want {
			t.Errorf("got %s, %v, want %s", data, err, want)
		}
	})
}
