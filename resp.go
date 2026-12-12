package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
)

// constants representing REDIS data-types
const (
	STRING  = '+'
	ERROR   = '-'
	INTEGER = ':'
	BULK    = '$'
	ARRAY   = '*'
)

// hold the values used in serialization/deserialization process
type Value struct {
	typ   string  // data type
	str   string  // value of string
	num   int     // value of integer
	bulk  string  // bulk strings
	array []Value // hold all values from arrays
}

// RESP protocol handler
type Resp struct {
	reader *bufio.Reader
}

func NewResp(rd io.Reader) *Resp {
	return &Resp{reader: bufio.NewReader(rd)}
}

// ====================================
//
//	READ
//
// ====================================
// reads the line from the buffer
// read one byte at a time until we reach ‘\r’, which indicates the end of the line.
// Then, we return the line without the last 2 bytes, which are ‘\r\n’,
// and the number of bytes in the line.
func (r *Resp) readLine() (line []byte, n int, err error) {
	for {
		b, err := r.reader.ReadByte()
		if err != nil {
			return nil, 0, err
		}
		n++
		line = append(line, b)
		if len(line) >= 2 && line[len(line)-2] == '\r' {
			break
		}
	}
	return line[:len(line)-2], n, nil
}

// reads the integer from the buffer.
func (r *Resp) readInteger() (x int, n int, err error) {
	line, n, err := r.readLine()
	if err != nil {
		return 0, 0, err
	}
	i64, err := strconv.ParseInt(string(line), 10, 64)
	if err != nil {
		return 0, n, err
	}
	return int(i64), n, nil
}

// Parsing or Deserialization
func (r *Resp) Read() (Value, error) {
	_type, err := r.reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch _type {
	case ARRAY:
		return r.readArray()
	case BULK:
		return r.readBulk()
	default:
		fmt.Printf("unknown type: %v", string(_type))
		return Value{}, nil
	}
}

// RESP array: *2\r\n$5\r\nhello\r\n$5\r\nworld\r\n
// Skip the first byte because we have already read it in the Read method.
// Read the integer that represents the number of elements in the array.
// Iterate over the array and for each line, call the Read method to parse the type according to the character at the beginning of the line.
// With each iteration, append the parsed value to the array in the Value object and return it.
func (r *Resp) readArray() (Value, error) {
	v := Value{}
	v.typ = "array"

	// read the length of array
	length, _, err := r.readInteger()
	if err != nil {
		return v, err
	}

	// foreach line, parse and read the value
	v.array = make([]Value, length)
	for i := 0; i < length; i++ {
		val, err := r.Read()
		if err != nil {
			return v, err
		}

		// add parsed value to array
		v.array[i] = val
	}
	return v, nil
}

// RESP bulk-string: $5\r\nhello\r\n
// Skip the first byte because we have already read it in the Read method.
// Read the integer that represents the number of bytes in the bulk string.
// Read the bulk string, followed by the ‘\r\n’ that indicates the end of the bulk string.
// Return the Value object.
func (r *Resp) readBulk() (Value, error) {
	v := Value{}
	v.typ = "bulk"

	// read the length of string
	length, _, err := r.readInteger()
	if err != nil {
		return v, err
	}

	// parse and read the value
	bulk := make([]byte, length)

	r.reader.Read(bulk)

	v.bulk = string(bulk)

	// Note that we call r.readLine() after reading the string to read the ‘\r\n’ that follows each bulk string.
	// If we don’t do this, the pointer will be left at ‘\r’ and
	// the Read method won’t be able to read the next bulk string correctly.
	r.readLine()

	return v, nil
}

// ====================================
//
//	WRITE
//
// ====================================

type Writer struct {
	writer io.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{writer: w}
}

// takes Value and writes the bytes it gets from the Marshal method to the Writer.
func (w *Writer) Write(v Value) error {
	var bytes = v.Marshal()

	_, err := w.writer.Write(bytes)
	if err != nil {
		return err
	}

	return nil
}

// call the specific method for each type based on the Value type.
// Marshal Value to bytes
func (v Value) Marshal() []byte {
	switch v.typ {
	case "array":
		return v.marshalArray()
	case "bulk":
		return v.marshalBulk()
	case "string":
		return v.marshalString()
	case "null":
		return v.marshallNull()
	case "error":
		return v.marshallError()
	default:
		return []byte{}
	}
}

// SIMPLE STRING: we create a byte array and add the String, followed by the CRLF (Carriage Return Line Feed)
func (v Value) marshalString() []byte {
	var bytes []byte

	bytes = append(bytes, STRING)
	bytes = append(bytes, v.str...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v Value) marshalBulk() []byte {
	var bytes []byte

	bytes = append(bytes, BULK)
	bytes = append(bytes, strconv.Itoa(len(v.bulk))...)
	bytes = append(bytes, '\r', '\n')
	bytes = append(bytes, v.bulk...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v Value) marshalArray() []byte {
	len := len(v.array)
	var bytes []byte
	bytes = append(bytes, ARRAY)
	bytes = append(bytes, strconv.Itoa(len)...)
	bytes = append(bytes, '\r', '\n')

	for i := 0; i < len; i++ {
		bytes = append(bytes, v.array[i].Marshal()...)
	}

	return bytes
}

func (v Value) marshallError() []byte {
	var bytes []byte
	bytes = append(bytes, ERROR)
	bytes = append(bytes, v.str...)
	bytes = append(bytes, '\r', '\n')

	return bytes
}

func (v Value) marshallNull() []byte {
	return []byte("$-1\r\n")
}
