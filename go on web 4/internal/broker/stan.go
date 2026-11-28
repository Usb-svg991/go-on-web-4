package broker

import (
    "encoding/json"
    "errors"
    "log"
    "time"

    "github.com/nats-io/stan.go"
    "kt4-cache-service/internal/model"
)

type Subscriber struct {
    conn stan.Conn
    sub  stan.Subscription
}

func Start(url, clusterID, clientID, channel string,
    save func(string, json.RawMessage) error) (*Subscriber, error) {

    conn, err := stan.Connect(clusterID, clientID,
        stan.NatsURL("nats://"+url),
        stan.ConnectWait(5*time.Second))
    if err != nil {
        return nil, err
    }

    sub, err := conn.Subscribe(channel, func(msg *stan.Msg) {
        var record model.Record
        if err := json.Unmarshal(msg.Data, &record); err != nil {
            log.Printf("invalid JSON message: %v", err)
            // Invalid messages are acknowledged to avoid an endless redelivery loop.
            _ = msg.Ack()
            return
        }
        if record.ID == "" || len(record.Data) == 0 || !json.Valid(record.Data) {
            log.Printf("message does not match envelope {id,data}; skipped")
            _ = msg.Ack()
            return
        }
        if err := save(record.ID, record.Data); err != nil {
            log.Printf("save message %q failed: %v", record.ID, err)
            return // no ACK: broker can redeliver
        }
        if err := msg.Ack(); err != nil {
            log.Printf("ack message %q failed: %v", record.ID, err)
        }
    }, stan.DurableName("kt4-service-durable"),
        stan.SetManualAckMode(),
        stan.AckWait(30*time.Second),
        stan.DeliverAllAvailable(),
        stan.MaxInflight(20))
    if err != nil {
        conn.Close()
        return nil, err
    }
    return &Subscriber{conn: conn, sub: sub}, nil
}

func (s *Subscriber) Close() {
    if s == nil {
        return
    }
    if s.sub != nil {
        if err := s.sub.Close(); err != nil && !errors.Is(err, stan.ErrBadSubscription) {
            log.Printf("subscription close: %v", err)
        }
    }
    if s.conn != nil {
        s.conn.Close()
    }
}
