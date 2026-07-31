package command

import (
	"fmt"

	"github.com/vesal-j/gocache/internal/utils"
)

func (c *CommandImpl) Publish(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'publish' command")
	}

	channel := args[0]
	message := args[1]

	count := c.PubSub.Publish(channel, message)
	return utils.MustEncodeRESP(fmt.Sprintf("%d", count))
}

func (c *CommandImpl) Subscribe(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'subscribe' command")
	}

	conn := c.CurrentConn
	if conn == nil {
		return utils.ToRESPError("ERR no connection")
	}

	ch := make(chan []string, 100)
	sub := c.PubSub.Subscribe(args, ch)

	c.Subscribers[sub] = ch

	result := make([]interface{}, 0, len(args)*2)
	for _, channel := range args {
		result = append(result, "subscribe")
		result = append(result, channel)
		result = append(result, fmt.Sprintf("%d", c.PubSub.SubscriberCount()))
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) Unsubscribe(args []string) []byte {
	if c.CurrentSub == nil {
		return []byte("+OK\r\n")
	}

	c.PubSub.Unsubscribe(args, c.CurrentSub)
	return []byte("+OK\r\n")
}

func (c *CommandImpl) PubSubChannels(args []string) []byte {
	pattern := "*"
	if len(args) > 0 {
		pattern = args[0]
	}

	channels := c.PubSub.Channels(pattern)
	return utils.MustEncodeRESP(channels)
}

func (c *CommandImpl) PubSubNumSub(args []string) []byte {
	result := c.PubSub.NumSub(args)
	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) PubSubNumpat(args []string) []byte {
	return utils.MustEncodeRESP(fmt.Sprintf("%d", c.PubSub.SubscriberCount()))
}

func (c *CommandImpl) PSubscribe(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'psubscribe' command")
	}

	result := make([]interface{}, 0, len(args)*2)
	for _, pattern := range args {
		result = append(result, "psubscribe")
		result = append(result, pattern)
		result = append(result, fmt.Sprintf("%d", c.PubSub.SubscriberCount()))
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) SSUBSCRIBE(args []string) []byte {
	return c.Subscribe(args)
}

func (c *CommandImpl) SUNSUBSCRIBE(args []string) []byte {
	return c.Unsubscribe(args)
}
