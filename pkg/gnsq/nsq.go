package gnsq

import (
	"hash/fnv"
	"log"
	"math/rand/v2"
	"sort"
	"time"

	"project/pkg/core"

	"github.com/nsqio/go-nsq"
)

type (
	Producer struct {
		producers []*nsq.Producer
		n         uint64
	}
	Consumer    = nsq.Consumer
	HandlerFunc func(*core.Context, *nsq.Message) error
)

func NewProducer(nsqds []string) *Producer {
	n := len(nsqds)
	if n == 0 {
		log.Fatal("nsqds is empty")
	}
	sort.Strings(nsqds)
	producers := make([]*nsq.Producer, n)
	cfg := nsq.NewConfig()
	for i, addr := range nsqds {
		producers[i] = initProducer(addr, cfg)
	}
	return &Producer{
		producers: producers,
		n:         uint64(n),
	}
}

func initProducer(addr string, cfg *nsq.Config) *nsq.Producer {
	p, err := nsq.NewProducer(addr, cfg)
	if err != nil {
		log.Fatal(err)
	}
	p.SetLogger(nil, nsq.LogLevelDebug)
	err = p.Ping()
	if err != nil {
		log.Fatal(err)
	}
	return p
}

func (p *Producer) takeProducer(key string) *nsq.Producer {
	var idx uint64
	if key == "" {
		idx = rand.Uint64N(p.n)
	} else {
		h := fnv.New64a()
		h.Write([]byte(key))
		idx = h.Sum64() % p.n
	}
	return p.producers[idx]
}

func (p *Producer) Publish(topic string, body []byte, key string) error {
	return p.takeProducer(key).Publish(topic, body)
}

func (p *Producer) DeferredPublish(topic string, delay time.Duration, body []byte, key string) error {
	return p.takeProducer(key).DeferredPublish(topic, delay, body)
}

func (p *Producer) MultiPublish(topic string, bodies [][]byte, key string) error {
	return p.takeProducer(key).MultiPublish(topic, bodies) // 不同key不支持批量投递
}

func (p *Producer) Stop() {
	for _, pd := range p.producers {
		pd.Stop()
	}
}

func NewConsumer(lookupds []string, topic, channel string, concurrency int, handler HandlerFunc) *Consumer {
	if len(lookupds) == 0 {
		log.Fatal("lookupds is empty")
	}
	cfg := nsq.NewConfig()
	cfg.MaxInFlight = concurrency
	consumer, err := nsq.NewConsumer(topic, channel, cfg)
	if err != nil {
		log.Fatal(err)
	}
	consumer.SetLogger(nil, nsq.LogLevelDebug)
	var fn nsq.HandlerFunc = func(msg *nsq.Message) (err error) {
		ctx := core.NewContext(string(msg.ID[:]), "", "", "")
		defer core.RecoverE(ctx, &err)
		return handler(ctx, msg)
	}
	consumer.AddConcurrentHandlers(fn, concurrency)
	err = consumer.ConnectToNSQLookupds(lookupds)
	if err != nil {
		log.Fatal(err)
	}
	return consumer
}
