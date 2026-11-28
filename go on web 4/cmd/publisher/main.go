package main

import (
    "encoding/json"
    "flag"
    "log"
    "os"
    "time"

    "github.com/nats-io/stan.go"
)

type Record struct {
    ID   string          `json:"id"`
    Data json.RawMessage `json:"data"`
}

func main() {
    id := flag.String("id", "sample-1", "record ID")
    channel := flag.String("channel", "messages", "STAN channel")
    file := flag.String("file", "model.json", "JSON message file")
    flag.Parse()

    raw, err := os.ReadFile(*file)
    if err != nil {
        log.Fatal(err)
    }
    var input map[string]json.RawMessage
    if err := json.Unmarshal(raw, &input); err != nil {
        log.Fatal(err)
    }

    recordID := *id
    if value, ok := input["id"]; ok {
        var fromFile string
        if json.Unmarshal(value, &fromFile) == nil && fromFile != "" {
            recordID = fromFile
        }
    }
    data := input["data"]
    if len(data) == 0 {
        data = raw
    }
    message, err := json.Marshal(Record{ID: recordID, Data: data})
    if err != nil {
        log.Fatal(err)
    }

    conn, err := stan.Connect("test-cluster", "kt4-publisher-"+time.Now().Format("150405"),
        stan.NatsURL("nats://127.0.0.1:4222"))
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    if err := conn.Publish(*channel, message); err != nil {
        log.Fatal(err)
    }
    log.Printf("published message with id=%s to channel=%s", recordID, *channel)
}
