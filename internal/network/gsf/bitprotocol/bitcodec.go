package bitprotocol

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"math"
	"reflect"
	"time"

	"github.com/dv1x3r/amazing-core/internal/network/gsf"
)

var epochUnix = time.Date(1, 3, 1, 0, 0, 0, 0, time.UTC).Unix()

// maxListElements limits the elements of all lists in one message,
// without it a small message with a false length allocates gigabytes.
const maxListElements = 10_000

// maxMessageSize limits the size of a message the server reads, the length format allows up to 256 MB.
const maxMessageSize = 1 << 20

type BitCodec struct {
}

func NewBitCodec() *BitCodec {
	return &BitCodec{}
}

// ReadMessage reads the length and the bytes of a message, the last byte is zero.
func (codec BitCodec) ReadMessage(stream *bufio.Reader) ([]byte, error) {
	length, err := codec.ReadLength(stream)
	if err != nil {
		return nil, err
	}

	if length == 0 {
		return nil, fmt.Errorf("empty message")
	} else if length > maxMessageSize {
		return nil, fmt.Errorf("message size %d is over %d", length, maxMessageSize)
	}

	data := make([]byte, length)
	if _, err := io.ReadFull(stream, data); err != nil {
		return nil, err
	} else if data[len(data)-1] != 0 {
		return nil, fmt.Errorf("invalid message")
	}

	return data, nil
}

func (BitCodec) Decode(data []byte) (*gsf.Header, gsf.BodyReader, error) {
	reader := NewBitReader(data)
	if reader.ReadBool() {
		return nil, nil, fmt.Errorf("null request")
	}
	header := &gsf.Header{}
	reader.ReadObject(header)
	return header, reader, nil
}

func (codec BitCodec) Encode(platform gsf.Platform, header *gsf.Header, body gsf.Serializable) ([]byte, error) {
	writer := NewBitWriter(platform)
	writer.WriteBool(false)
	writer.WriteObject(header)
	writer.WriteObject(body)

	message := &bytes.Buffer{}
	writer.CommitTo(message)
	message.WriteByte(0)

	packet := &bytes.Buffer{}
	if err := codec.WriteLength(packet, message.Len()); err != nil {
		return nil, err
	}
	packet.Write(message.Bytes())
	return packet.Bytes(), nil
}

/*
ReadLength decodes an integer length from a variable-length format.

The function reads bytes from the provided reader and reconstructs the length by using the most significant bit (MSB) to indicate whether there are more bytes.
  - Each byte contributes 7 bits to the length, with the MSB (0x80) being used to chain subsequent bytes.
  - The process stops when a byte with an MSB of 0 is encountered, indicating that the final byte has been read.

The function returns the decoded length and any potential error encountered while reading from the reader.
*/
func (BitCodec) ReadLength(reader io.ByteReader) (int, error) {
	length := 0
	for range 4 {
		b, err := reader.ReadByte()
		if err != nil {
			return 0, err
		}

		// Shift the current length to make room for the next 7 bits
		// (in case of multiple bytes)
		length <<= 7

		// Contribute 7 bits to the length
		length |= 0x7F & int(b)

		// Stop when MSB of 0 is encountered
		if (0x80 & b) == 0 {
			return length, nil
		}
	}
	return 0, fmt.Errorf("length is out of range: more than 4 bytes")
}

/*
WriteLength encodes an integer length into a variable-length format and writes it to the writer.

The encoding uses the most significant bit (MSB) of each byte to indicate if there are additional bytes.
  - A single byte is used for lengths <= 127.
  - Two bytes for lengths <= 16,383.
  - Three bytes for lengths <= 2,097,151.
  - Four bytes for lengths <= 268,435,455.

The function ensures that the length is within the valid range (0 to 268,435,455) and errors if the length exceeds this range.
*/
func (BitCodec) WriteLength(writer io.ByteWriter, length int) error {
	if length > 268_435_455 {
		return fmt.Errorf("length is out of range: %d bytes", length)
	}
	// Write the most significant 7 bits of the length, with MSB set to 1 if another byte follows
	if length > 2_097_151 {
		writer.WriteByte(byte(0x80 | (0x7F & (length >> 21))))
	}
	if length > 16_383 {
		writer.WriteByte(byte(0x80 | (0x7F & (length >> 14))))
	}
	if length > 127 {
		writer.WriteByte(byte(0x80 | (0x7F & (length >> 7))))
	}
	return writer.WriteByte(byte(0x7F & length))
}

type BitReader struct {
	stream       *BitStream
	listElements int // the elements of all lists read so far
}

func NewBitReader(data []byte) *BitReader {
	return &BitReader{stream: NewBitStreamWithData(data)}
}

func (br *BitReader) ReadListLength() int {
	length := int(br.ReadInt32())
	if length > maxListElements-br.listElements {
		panic(fmt.Sprintf("message has more than %d list elements", maxListElements))
	}
	br.listElements += max(length, 0)
	return length
}

func (br *BitReader) ReadObject(value gsf.Deserializable) bool {
	if br.stream.Get() {
		return false
	}
	value.Deserialize(br)
	return true
}

func (br *BitReader) GetByte() byte {
	return br.stream.GetByte()
}

func (br *BitReader) ReadBool() bool {
	return br.stream.Get()
}

func (br *BitReader) ReadInt16() int16 {
	return int16(br.stream.GetIntCompressed(2))
}

func (br *BitReader) ReadInt32() int32 {
	return int32(br.stream.GetIntCompressed(4))
}

func (br *BitReader) ReadInt64() int64 {
	return br.stream.GetIntCompressed(8)
}

func (br *BitReader) ReadFloat32() float32 {
	bits := uint32(br.stream.GetInt(4))
	return math.Float32frombits(bits)
}

func (br *BitReader) ReadFloat64() float64 {
	bits := uint64(br.stream.GetInt(8))
	return math.Float64frombits(bits)
}

func (br *BitReader) ReadChar() rune {
	return rune(br.stream.GetIntCompressed(2))
}

func (br *BitReader) ReadString() string {
	length := br.stream.GetIntCompressed(4)
	array := br.stream.GetBytesAligned(int(length))
	return string(array)
}

func (br *BitReader) ReadBytes() []byte {
	length := br.stream.GetIntCompressed(4)
	array := br.stream.GetBytesAligned(int(length))
	return array
}

func (br *BitReader) ReadUtcDate() gsf.UnixTime {
	if br.stream.Get() {
		return gsf.UnixTime{}
	}
	seconds := max(br.stream.GetInt(8)-31_622_400, 0)
	return gsf.UnixTime{Time: time.Unix(seconds+epochUnix, 0).UTC()}
}

type BitWriter struct {
	stream   *BitStream
	platform gsf.Platform
}

func NewBitWriter(platform gsf.Platform) *BitWriter {
	return &BitWriter{stream: NewBitStream(), platform: platform}
}

func (bw *BitWriter) Platform() gsf.Platform {
	return bw.platform
}

func (bw *BitWriter) CommitTo(writer io.Writer) {
	writer.Write(bw.stream.buf[:bw.stream.Length()])
}

func (bw *BitWriter) WriteObject(value gsf.Serializable) {
	if value == nil {
		bw.stream.Put(true)
		return
	}

	// Serializable values may be pointers. A typed nil pointer stored in
	// an interface is not equal to nil, so check it before calling Serialize.
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		bw.stream.Put(true)
		return
	}

	bw.stream.Put(false)
	value.Serialize(bw)
}

func (bw *BitWriter) PutByte(value byte) {
	bw.stream.PutByte(value)
}

func (bw *BitWriter) WriteBool(value bool) {
	bw.stream.Put(value)
}

func (bw *BitWriter) WriteInt16(value int16) {
	bw.stream.PutIntCompressed(int64(value), 2)
}

func (bw *BitWriter) WriteInt32(value int32) {
	bw.stream.PutIntCompressed(int64(value), 4)
}

func (bw *BitWriter) WriteInt64(value int64) {
	bw.stream.PutIntCompressed(value, 8)
}

func (bw *BitWriter) WriteFloat32(value float32) {
	bits := int64(math.Float32bits(value))
	bw.stream.PutInt(bits, 4)
}

func (bw *BitWriter) WriteFloat64(value float64) {
	bits := int64(math.Float64bits(value))
	bw.stream.PutInt(bits, 8)
}

func (bw *BitWriter) WriteChar(value rune) {
	bw.stream.PutIntCompressed(int64(value), 2)
}

func (bw *BitWriter) WriteString(value string) {
	if len(value) > 2_147_483_647 {
		panic("string is too large to encode")
	}
	bw.stream.PutIntCompressed(int64(len(value)), 4)
	bw.stream.PutBytesAligned([]byte(value))
}

func (bw *BitWriter) WriteBytes(array []byte) {
	if len(array) > 2_147_483_647 {
		panic("array is too large to encode")
	}
	bw.stream.PutIntCompressed(int64(len(array)), 4)
	bw.stream.PutBytesAligned(array)
}

func (bw *BitWriter) WriteUtcDate(value gsf.UnixTime) {
	if bw.stream.Put(value.IsZero()) {
		return
	}
	seconds := value.UTC().Unix() - epochUnix + 31_622_400
	bw.stream.PutInt(seconds, 8)
}
