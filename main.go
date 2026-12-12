package main

import (
	"fmt"
	"net"
	"strings"
)

// \r\n -> CRLF -> Carriage Return Line Feed
// RESP -> REDIS Serialization Protocol
// *n -> array of n elements
// $m -> string of m characters
// RESP -> *3\r\n$3\r\nset\r\n$3\r\nkey\r\n$5\r\nvalue
// *3
// $3
// set
// $3
// key
// $5
// value
func main() {
	fmt.Println("***** Build your own REDIS *****")

	// // example of how RESP string is read
	// input := "$5\r\nAdmin\r\n"
	// reader := bufio.NewReader(strings.NewReader(input))
	// // read the data type byte '$'
	// b, _ := reader.ReadByte()
	// fmt.Println("type: ", string(b))
	// if b != '$' {
	// 	fmt.Println("invalid type, expecting BULK STRINGS only")
	// 	os.Exit(1)
	// }
	// // read the size byte '5'
	// size, _ := reader.ReadByte()
	// fmt.Println("size: ", string(size))

	// strSize, _ := strconv.ParseInt(string(size), 10, 64)

	// // consume \r
	// r, _ := reader.ReadByte()
	// fmt.Println("r: ", string(r))

	// // consume \n
	// n, _ := reader.ReadByte()
	// fmt.Println("n: ", string(n))

	// // read the key of size strSize
	// key := make([]byte, strSize)
	// reader.Read(key)
	// fmt.Println("key: ", string(key))

	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println(err)
		return
	}

	aof, err := NewAof("database.aof")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer aof.Close()

	aof.Read(func(value Value) {
		command := strings.ToUpper(value.array[0].bulk)
		args := value.array[1:]

		handler, ok := Handlers[command]
		if !ok {
			fmt.Println("Invalid command: ", command)
			return
		}

		handler(args)
	})

	conn, err := l.Accept()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()

	for {
		// buf := make([]byte, 1024)

		// _, err = conn.Read(buf)
		// if err != nil {
		// 	if err == io.EOF {
		// 		break
		// 	}
		// 	fmt.Println("error reading from client: ", err.Error())
		// 	os.Exit(1)
		// }

		resp := NewResp(conn)
		value, err := resp.Read()
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(value)

		// _ = value
		if value.typ != "array" {
			fmt.Println("Invalid request, expected array")
			continue
		}

		if len(value.array) == 0 {
			fmt.Println("Invalid request, expected array length > 0")
			continue
		}

		command := strings.ToUpper(value.array[0].bulk)
		args := value.array[1:]

		// Value{
		// 	typ: "array",
		// 	array: []Value{
		// 		Value{typ: "bulk", bulk: "SET"},
		// 		Value{typ: "bulk", bulk: "name"},
		// 		Value{typ: "bulk", bulk: "Admin"},
		// 	},
		// }
		// command := Value{typ: "bulk", bulk: "SET"}.bulk // "SET"

		// args := []Value{
		// 	Value{typ: "bulk", bulk: "name"},
		// 	Value{typ: "bulk", bulk: "Admin"},
		// }
		writer := NewWriter(conn)
		handler, ok := Handlers[command]
		if !ok {
			fmt.Println("Invalid command: ", command)
			writer.Write(Value{typ: "string", str: ""})
			continue
		}

		if command == "SET" || command == "HSET" {
			aof.Write(value)
		}

		result := handler(args)
		writer.Write(result)
		// writer.Write(Value{typ: "string", str: "OK"})

		// // redis PONG
		// conn.Write([]byte("+OK\r\n"))
	}

}
