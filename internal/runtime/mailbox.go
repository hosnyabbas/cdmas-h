package runtime

type Mailbox struct {
	queue []Message
}

func NewMailbox() *Mailbox {

	return &Mailbox{
		queue: make([]Message, 0),
	}
}

func (m *Mailbox) Push(msg Message) {

	m.queue = append(m.queue, msg)
}

func (m *Mailbox) Pop() (Message, bool) {

	if len(m.queue) == 0 {

		return Message{}, false
	}

	msg := m.queue[0]

	m.queue = m.queue[1:]

	return msg, true
}

func (m *Mailbox) Size() int {

	return len(m.queue)
}
