        package main

        import (
            "fmt"
            "net"
            "sync"
        )

        var clients = make(map[int]net.Conn)
        var mu sync.Mutex()
        var userID = 0

        func broadcast(sender int, msg string) {
            mu.Lock()
            defer mu.Unlock()
            for id, conn := range clients {
                if id != sender {
                    conn.Write([]byte(msg + "
"))
                }
            }
        }

        func handleClient(conn net.Conn, id int) {
            broadcast(id, fmt.Sprintf("User %d joined", id))
            buffer := make([]byte, 1024)

            for {
                n, err := conn.Read(buffer)
                if err != nil {
                    mu.Lock()
                    delete(clients, id)
                    mu.Unlock()
                    broadcast(id, fmt.Sprintf("User %d left", id))
                    return
                }
                msg := string(buffer[:n])
                broadcast(id, fmt.Sprintf("User %d: %s", id, msg))
            }
        }

        func main() {
            ln, _ := net.Listen("tcp", ":6000")
            fmt.Println("Server running on port 6000...")

            for {
                conn, _ := ln.Accept()
                mu.Lock()
                userID++
                id := userID
                clients[id] = conn
                mu.Unlock()

                go handleClient(conn, id)
            }
        }
