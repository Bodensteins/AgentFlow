package runner

import "bytes"

// 64KB缓冲区
const outputLimit = 64 * 1024

type CappedOutput struct {
	// 缓冲区。超出缓冲区则截断后续数据，truncated=true
	buf       bytes.Buffer
	truncated bool
}

// 写数据流进缓冲区
func (c *CappedOutput) Write(p []byte) (int, error) {
	received := len(p)
	remaining := outputLimit - c.buf.Len()

	// 接收的数据超过剩余缓冲区大小则截断
	if received > remaining {
		c.truncated = true
		p = p[:remaining]
	}

	// 写缓冲区
	c.buf.Write(p)
	return received, nil
}

func (c *CappedOutput) String() string {
	return c.buf.String()
}

func (c *CappedOutput) Truncated() bool {
	return c.truncated
}
