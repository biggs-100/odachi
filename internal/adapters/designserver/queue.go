package designserver

// queueEntry is one saved record the canvas wants delivered to the session:
// a comment or a part, with where it lives in its file's slice.
type queueEntry struct {
	index     int
	id        string
	createdAt string
	text      string
}

// queueStage names which step of the save-then-queue protocol failed, so the
// route can tell the human the truth about what was and was not delivered.
type queueStage string

const (
	queueEnqueue queueStage = "enqueue"
	queuePersist queueStage = "persist"
)

// queueFailure wraps the error with the stage it happened at.
type queueFailure struct {
	stage queueStage
	err   error
}

func (f *queueFailure) Error() string { return f.err.Error() }
func (f *queueFailure) Unwrap() error { return f.err }

// queueOne delivers one message and persists its sentAt mark. On a write
// failure the message is removed again and clear() undoes the mark, so nothing
// is ever delivered whose state was not saved. It returns false with no error
// when there is no session to deliver to.
func (s *Server) queueOne(entry queueEntry, mark func(index int, sentAt string), clear func(), write func() error, sentAt string) (bool, error) {
	queued, err := s.enqueue(entry.id, entry.createdAt, entry.text)
	if err != nil {
		return false, &queueFailure{stage: queueEnqueue, err: err}
	}
	if !queued {
		return false, nil
	}
	mark(entry.index, sentAt)
	if err := write(); err != nil {
		s.dequeue(entry.id)
		clear()
		return false, &queueFailure{stage: queuePersist, err: err}
	}
	return true, nil
}

// queueBatch delivers every unsent entry in one pass and persists the sentAt
// marks once. A failure at either step removes every message this pass queued.
func (s *Server) queueBatch(entries []queueEntry, mark func(index int, sentAt string), write func() error, sentAt string) (int, error) {
	queued := make([]queueEntry, 0, len(entries))
	for _, entry := range entries {
		sent, err := s.enqueue(entry.id, entry.createdAt, entry.text)
		if err != nil {
			for _, done := range queued {
				s.dequeue(done.id)
			}
			return 0, &queueFailure{stage: queueEnqueue, err: err}
		}
		if sent {
			queued = append(queued, entry)
		}
	}
	if len(queued) == 0 {
		return 0, nil
	}
	for _, entry := range queued {
		mark(entry.index, sentAt)
	}
	if err := write(); err != nil {
		for _, entry := range queued {
			s.dequeue(entry.id)
		}
		return 0, &queueFailure{stage: queuePersist, err: err}
	}
	return len(queued), nil
}
