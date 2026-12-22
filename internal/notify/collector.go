package notify

import (
	"fmt"
	"os"
)

// Collector 实现 skland.Logger 接口：控制台输出 + 通知消息收集，最后统一推送。
type Collector struct {
	notifier *Notifier
	messages []string
	hasError bool
}

// NewCollector 创建消息收集器。
func NewCollector(notifier *Notifier) *Collector {
	return &Collector{notifier: notifier}
}

// Log 仅输出到控制台。
func (c *Collector) Log(msg string) {
	fmt.Println(msg)
}

// Info 输出到控制台并收集到通知。
func (c *Collector) Info(msg string) {
	fmt.Println(msg)
	c.messages = append(c.messages, msg)
}

// InfoError 输出错误到控制台并收集到通知。
func (c *Collector) InfoError(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	c.messages = append(c.messages, msg)
	c.hasError = true
}

// Notify 仅收集到通知。
func (c *Collector) Notify(msg string) {
	c.messages = append(c.messages, msg)
}

// NotifyError 收集错误信息到通知。
func (c *Collector) NotifyError(msg string) {
	c.messages = append(c.messages, msg)
	c.hasError = true
}

// HasError 返回是否出现过错误。
func (c *Collector) HasError() bool { return c.hasError }

// Push 将收集到的消息作为一条通知推送出去。
func (c *Collector) Push() error {
	title := "【森空岛每日签到】"
	body := ""
	for i, m := range c.messages {
		if i > 0 {
			body += "\n\n"
		}
		body += m
	}
	return c.notifier.Send(Message{Title: title, Body: body})
}
