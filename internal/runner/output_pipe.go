package runner

import (
	"io"
	"os"
	"time"
)

type outputPipe struct {
	reader *os.File
	writer *os.File
	done   chan error
}

// 创建管道并启用输出复制协程
func newOutputPipe(dst io.Writer) (*outputPipe, error) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, err
	}

	p := &outputPipe{
		reader: reader,
		writer: writer,
		done:   make(chan error, 1),
	}

	// 单独的协程，将管道读端的数据写入缓冲区，直到EOF或err
	go func() {
		_, err := io.Copy(
			dst,
			reader,
		)

		p.done <- err
	}()

	return p, nil
}

// 等待输出结束
func (p *outputPipe) wait() error {
	defer p.reader.Close()

	err := p.reader.SetReadDeadline(
		time.Now().Add(time.Second),
	)

	if err != nil {
		p.reader.Close()
		<-p.done
		return err
	}

	return <-p.done
}
