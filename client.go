        package main

        import (
            "bufio"
            "fmt"
            "net"
            "os"
        )

        func main() {
            conn, _ := net.Dial("tcp", "localhost:6000")
            fmt.Println("Connected to chat server")

            go func() {
                for {
                    msg, _ := bufio.NewReader(conn).ReadString('
')
                    fmt.Print(msg)
                }
            }()

            for {
                text, _ := bufio.NewReader(os.Stdin).ReadString('
')
                conn.Write([]byte(text))
            }
        }
