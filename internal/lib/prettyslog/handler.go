package prettyslog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
)

func suppressDefaults(next func([]string, slog.Attr) slog.Attr) func([]string, slog.Attr) slog.Attr {
	return func(groups []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey || a.Key == slog.LevelKey || a.Key == slog.MessageKey {
			return slog.Attr{}
		}
		if next == nil {
			return a
		}
		return next(groups, a)
	}
}

type Handler struct {
	mu      *sync.Mutex
	buf     *bytes.Buffer
	handler slog.Handler
}

func NewHandler(opts *slog.HandlerOptions) *Handler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}

	buf := &bytes.Buffer{}

	return &Handler{
		mu:  &sync.Mutex{},
		buf: buf,
		handler: slog.NewJSONHandler(buf, &slog.HandlerOptions{
			Level:       opts.Level,
			AddSource:   opts.AddSource,
			ReplaceAttr: suppressDefaults(opts.ReplaceAttr),
		}),
	}
}

func (h *Handler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.handler.Enabled(ctx, level)
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &Handler{handler: h.handler.WithAttrs(attrs), buf: h.buf, mu: h.mu}
}

func (h *Handler) WithGroup(name string) slog.Handler {
	return &Handler{handler: h.handler.WithGroup(name), buf: h.buf, mu: h.mu}
}

func (h *Handler) Handle(ctx context.Context, r slog.Record) error {
	level := r.Level.String() + ":"

	switch r.Level {
	case slog.LevelDebug:
		level = Colorize(LightGray, level)
	case slog.LevelInfo:
		level = Colorize(Cyan, level)
	case slog.LevelWarn:
		level = Colorize(LightYellow, level)
	case slog.LevelError:
		level = Colorize(LightRed, level)
	}

	attrs, err := h.computeAttrs(ctx, r)
	if err != nil {
		return err
	}

	message := r.Message
	switch r.Message {
	case "http request":
		message = processHTTP(r.Message, attrs)
	case "gsf service", "gsf notify", "gsf unhandled":
		message = processGSF(r.Message, attrs)
	}

	data, err := json.MarshalIndent(attrs, "", "  ")
	if err != nil {
		return fmt.Errorf("error when marshaling attrs: %w", err)
	}

	timestamp := Colorize(LightGray, r.Time.Format("[15:04:05.000]"))
	attributes := Colorize(LightGray, string(data))

	fmt.Println(timestamp, level, message, attributes)
	return nil
}

func (h *Handler) computeAttrs(ctx context.Context, r slog.Record) (map[string]any, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	defer h.buf.Reset()

	if err := h.handler.Handle(ctx, r); err != nil {
		return nil, fmt.Errorf("error when calling inner handler's Handle: %w", err)
	}

	// UseNumber keeps int64 values exact instead of rounding them through float64.
	var attrs map[string]any
	dec := json.NewDecoder(h.buf)
	dec.UseNumber()
	if err := dec.Decode(&attrs); err != nil {
		return nil, fmt.Errorf("error when unmarshaling inner handler's Handle result: %w", err)
	}

	return attrs, nil
}

func processHTTP(message string, attrs map[string]any) string {
	status := take(attrs, "status")
	statusColor := Green
	if code, _ := strconv.Atoi(status); code >= 500 {
		statusColor = Red
	} else if code >= 300 {
		statusColor = Yellow
	}

	return fmt.Sprintf(
		"%s %s %s %s %s %s %s",
		message,
		take(attrs, "remote_ip"),
		Colorize(statusColor, status+" "+take(attrs, "status_text")),
		take(attrs, "host"),
		take(attrs, "method"),
		take(attrs, "uri"),
		take(attrs, "latency"),
	)
}

func processGSF(message string, attrs map[string]any) string {
	return fmt.Sprintf(
		"%s %s %s %s | %s | %s | ID %s Flags %s %s | %s",
		message,
		take(attrs, "remote_ip"),
		Colorize(Green, take(attrs, "result_code")+" "+take(attrs, "result_code_text")),
		Colorize(Green, take(attrs, "app_code")+" "+take(attrs, "app_code_text")),
		take(attrs, "svc_class")+" "+take(attrs, "svc_class_text"),
		take(attrs, "msg_type")+" "+take(attrs, "msg_type_text"),
		take(attrs, "request_id"),
		take(attrs, "flags"),
		take(attrs, "response_flags"),
		take(attrs, "latency"),
	)
}

// take moves the attribute from attrs into the message, "-" when there is none.
func take(attrs map[string]any, key string) string {
	value, ok := attrs[key]
	if !ok {
		return "-"
	}
	delete(attrs, key)
	return fmt.Sprint(value)
}
