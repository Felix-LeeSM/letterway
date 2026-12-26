package store

import (
	"context"
	"errors"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/letters"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/photos"
	"github.com/Felix-LeeSM/heyagent/internal/photos/objectstore"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("letter record not found")
	ErrConflict = errors.New("letter state conflict")
)

type Store struct{ Pool *pgxpool.Pool }

const pendingJobJoin = ` LEFT JOIN reply_jobs j ON j.thread_id=t.id AND j.status NOT IN ('delivered','abandoned') `

type InboxRow struct {
	PersonaID string
	Unread    int
	State     letters.Progress
	LastAt    time.Time
	Due       *time.Time
	Preview   string
	HasPhoto  bool
}

type ThreadView struct {
	State   letters.Progress `json:"state"`
	Due     *time.Time       `json:"due"`
	Letters []map[string]any `json:"letters"`
}

type NotificationRow struct {
	ID      string    `json:"id"`
	Persona *string   `json:"persona"`
	Kind    string    `json:"kind"`
	Created time.Time `json:"created"`
	Read    bool      `json:"read"`
}

type PhotoRecord struct {
	Photo photos.Photo
	Full  string
	Thumb string
}

type AdminJob struct {
	ID      string     `json:"id"`
	Persona string     `json:"persona"`
	User    string     `json:"user"`
	Status  string     `json:"status"`
	Error   *string    `json:"error"`
	Next    *time.Time `json:"next"`
	Attempt int        `json:"attempt"`
	Due     time.Time  `json:"due"`
}

type JobInputRef struct {
	JobID    int64
	ThreadID int64
}

func (s Store) Favourites(ctx context.Context, userID int64, personaIDs []string) (map[string]bool, error) {
	out := make(map[string]bool, len(personaIDs))
	if len(personaIDs) == 0 {
		return out, nil
	}
	rows, err := s.Pool.Query(ctx, "SELECT persona_id FROM user_favourites WHERE user_id=$1 AND persona_id=ANY($2)", userID, personaIDs)
	if err != nil {
		return nil, err
	}
	var id string
	_, err = pgx.ForEachRow(rows, []any{&id}, func() error {
		out[id] = true
		return nil
	})
	return out, err
}

func (s Store) SetFavourite(ctx context.Context, userID int64, personaID string, favourite bool) error {
	query := "DELETE FROM user_favourites WHERE user_id=$1 AND persona_id=$2"
	if favourite {
		query = "INSERT INTO user_favourites(user_id,persona_id) VALUES($1,$2) ON CONFLICT DO NOTHING"
	}
	_, err := s.Pool.Exec(ctx, query, userID, personaID)
	return err
}

func (s Store) SaveUserLetter(ctx context.Context, sheet persona.Sheet, userID int64, text string, uploads []objectstore.Upload, at time.Time) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var thread, id int64
		if err := tx.QueryRow(ctx, `INSERT INTO threads(user_id,persona_id) VALUES($1,$2)
ON CONFLICT(user_id,persona_id) DO UPDATE SET last_activity_at=now() RETURNING id`, userID, sheet.PersonaID).Scan(&thread); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO relationship_state(thread_id,first_letter_at) VALUES($1,now()) ON CONFLICT DO NOTHING", thread); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO letters(thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at)
SELECT $1,coalesce(max(seq),0)+1,'user',$2,$3,now(),now() FROM letters WHERE thread_id=$1 RETURNING id`, thread, letters.Split(text), text).Scan(&id); err != nil {
			return err
		}
		for _, u := range uploads {
			if err := u.Attach(ctx, tx, id); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `WITH candidate AS (
SELECT id FROM reply_jobs WHERE thread_id=$1 AND status='queued' AND scheduled_write_at>$3 FOR UPDATE
), eligible AS (
SELECT c.id FROM candidate c JOIN reply_job_inputs i ON i.job_id=c.id JOIN letters l ON l.id=i.letter_id
WHERE NOT EXISTS(SELECT FROM letters pending WHERE pending.thread_id=$1 AND pending.sender='user' AND pending.id!=$2 AND NOT EXISTS(SELECT FROM reply_job_inputs used WHERE used.letter_id=pending.id))
GROUP BY c.id HAVING count(l.read_at)=0 AND sum(char_length(l.original_text))+$4<=$6
AND sum((SELECT count(*) FROM letter_photos f WHERE f.letter_id=l.id))+$5<=$7)
INSERT INTO reply_job_inputs(job_id,thread_id,letter_id) SELECT id,$1,$2 FROM eligible`, thread, id, at, len([]rune(text)), len(uploads), letters.MaxBatchRunes, letters.MaxBatchPhotos)
		if err != nil {
			return err
		}
		return Queue(ctx, tx, thread, sheet, at)
	})
}

func (s Store) ListInbox(ctx context.Context, userID int64) ([]InboxRow, error) {
	rows, err := s.Pool.Query(ctx, `SELECT t.persona_id,t.unread_count,coalesce(j.status,''),coalesce(j.attempt_count,0),t.last_activity_at,
CASE WHEN j.status='scheduled' THEN j.deliver_at END,
coalesce((SELECT left(original_text,120) FROM letters WHERE thread_id=t.id AND delivered_at IS NOT NULL ORDER BY seq DESC LIMIT 1),''),
EXISTS(SELECT FROM letter_photos f WHERE f.letter_id=(SELECT id FROM letters WHERE thread_id=t.id AND delivered_at IS NOT NULL ORDER BY seq DESC LIMIT 1))
FROM threads t`+pendingJobJoin+`WHERE t.user_id=$1 ORDER BY (t.unread_count>0) DESC,t.last_activity_at DESC,t.id`, userID)
	if err != nil {
		return nil, err
	}
	var out []InboxRow
	var row InboxRow
	var jobStatus string
	var jobAttempts int
	_, err = pgx.ForEachRow(rows, []any{&row.PersonaID, &row.Unread, &jobStatus, &jobAttempts, &row.LastAt, &row.Due, &row.Preview, &row.HasPhoto}, func() error {
		row.State = letters.JobProgress(jobStatus, jobAttempts)
		out = append(out, row)
		return nil
	})
	return out, err
}

func (s Store) GetThread(ctx context.Context, userID int64, personaID string) (ThreadView, error) {
	view := ThreadView{State: letters.ProgressEmpty, Letters: []map[string]any{}}
	// Read-only repeatable-read snapshot keeps job status and letters consistent without row locks.
	err := pgx.BeginTxFunc(ctx, s.Pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var threadID int64
		var jobStatus string
		var jobAttempts int
		err := tx.QueryRow(ctx, `SELECT t.id,coalesce(j.status,''),coalesce(j.attempt_count,0),CASE WHEN j.status='scheduled' THEN j.deliver_at END FROM threads t`+pendingJobJoin+`
WHERE t.user_id=$1 AND t.persona_id=$2`, userID, personaID).Scan(&threadID, &jobStatus, &jobAttempts, &view.Due)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		view.State = letters.JobProgress(jobStatus, jobAttempts)
		rows, err := tx.Query(ctx, `SELECT jsonb_build_object('id',l.id::text,'from',l.sender,'body',l.paragraphs,'sent',l.sent_at,'read',l.read_at,
'photos',ARRAY(SELECT id::text FROM letter_photos WHERE letter_id=l.id ORDER BY id),
'notes',ARRAY(SELECT jsonb_build_object('id',id::text,'kind',kind,'paragraph',paragraph_index,'sentence',sentence_index) FROM letter_notes WHERE letter_id=l.id AND visible_at<=now()))
FROM letters l WHERE l.thread_id=$1 AND l.delivered_at IS NOT NULL ORDER BY l.seq`, threadID)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
		if err != nil {
			return err
		}
		if list != nil {
			view.Letters = list
		}
		return nil
	})
	return view, err
}

func (s Store) MarkThreadRead(ctx context.Context, userID int64, personaID, letterID string) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var thread, through int64
		err := tx.QueryRow(ctx, `SELECT t.id,l.seq FROM threads t JOIN letters l ON l.thread_id=t.id WHERE t.user_id=$1 AND t.persona_id=$2 AND l.id::text=$3 AND l.delivered_at IS NOT NULL FOR UPDATE OF t`, userID, personaID, letterID).Scan(&thread, &through)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE letters SET read_at=now() WHERE thread_id=$1 AND seq<=$2 AND sender='persona' AND delivered_at IS NOT NULL AND read_at IS NULL`, thread, through); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE threads SET unread_count=(SELECT count(*) FROM letters WHERE thread_id=$1 AND sender='persona' AND delivered_at IS NOT NULL AND read_at IS NULL) WHERE id=$1`, thread)
		return err
	})
}

const ownedNotesClause = ` FROM letter_notes n JOIN threads t ON t.id=n.thread_id JOIN letters l ON l.id=n.letter_id
LEFT JOIN saved_notes s ON s.letter_note_id=n.id AND s.user_id=t.user_id
WHERE t.user_id=$1 AND n.visible_at<=now() AND l.delivered_at<=now() `

func (s Store) SetNoteSaved(ctx context.Context, userID, noteID int64, saved bool) error {
	query := "INSERT INTO saved_notes(user_id,thread_id,letter_note_id) SELECT t.user_id,t.id,n.id" + ownedNotesClause + " AND n.id=$2 ON CONFLICT DO NOTHING"
	if !saved {
		query = "DELETE FROM saved_notes WHERE user_id=$1 AND letter_note_id=$2"
	}
	tag, err := s.Pool.Exec(ctx, query, userID, noteID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s Store) ListNotes(ctx context.Context, userID, noteID int64) ([]map[string]any, error) {
	rows, err := s.Pool.Query(ctx, `SELECT jsonb_build_object('id',n.id::text,'persona',t.persona_id,'kind',n.kind,'original',n.original_text,
'context',coalesce((SELECT string_agg(s,' ') FROM jsonb_array_elements_text(CASE WHEN jsonb_typeof(l.paragraphs->(n.paragraph_index-1))='array' THEN l.paragraphs->(n.paragraph_index-1) ELSE '[]'::jsonb END) s),''),
'suggestion',n.suggestion,'alternative',n.alt_suggestion,'tone',n.tone_label,'explanation',n.explanation,'saved',s.user_id IS NOT NULL)`+ownedNotesClause+
		" AND (($2::bigint=0 AND s.user_id IS NOT NULL) OR n.id=$2) ORDER BY n.visible_at DESC,n.id DESC", userID, noteID)
	if err != nil {
		return nil, err
	}
	notes, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
	if err != nil {
		return nil, err
	}
	if notes == nil {
		return []map[string]any{}, nil
	}
	return notes, nil
}

func (s Store) ListNotifications(ctx context.Context, userID int64) ([]NotificationRow, int, error) {
	rows, err := s.Pool.Query(ctx, `SELECT n.id::text,t.persona_id,n.kind,n.created_at,n.read_at IS NOT NULL
FROM notifications n LEFT JOIN threads t ON t.id=n.thread_id AND t.user_id=n.user_id WHERE n.user_id=$1 ORDER BY n.created_at DESC,n.id DESC`, userID)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[NotificationRow])
	if err != nil {
		return nil, 0, err
	}
	unread := 0
	for _, item := range items {
		if !item.Read {
			unread++
		}
	}
	return items, unread, nil
}

func (s Store) MarkNotificationRead(ctx context.Context, userID, id int64) error {
	tag, err := s.Pool.Exec(ctx, "UPDATE notifications SET read_at=coalesce(read_at,now()) WHERE user_id=$1 AND id=$2", userID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

func (s Store) MarkAllNotificationsRead(ctx context.Context, userID int64) error {
	_, err := s.Pool.Exec(ctx, "UPDATE notifications SET read_at=coalesce(read_at,now()) WHERE user_id=$1 AND read_at IS NULL", userID)
	return err
}

func (s Store) LookupPhoto(ctx context.Context, id string) (PhotoRecord, error) {
	var rec PhotoRecord
	err := s.Pool.QueryRow(ctx, `SELECT f.source,t.user_id,l.delivered_at IS NOT NULL,f.object_key,coalesce(f.thumb_object_key,f.object_key)
FROM letter_photos f JOIN letters l ON l.id=f.letter_id JOIN threads t ON t.id=l.thread_id WHERE f.id=$1 AND l.delivered_at<=now()`, id).Scan(&rec.Photo.Source, &rec.Photo.Owner, &rec.Photo.Delivered, &rec.Full, &rec.Thumb)
	if errors.Is(err, pgx.ErrNoRows) {
		return PhotoRecord{}, ErrNotFound
	}
	return rec, err
}

func (s Store) AdminTransitionJob(ctx context.Context, id int64, action string, roster [16]persona.Sheet, at time.Time) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var thread int64
		var person, current string
		err := tx.QueryRow(ctx, `SELECT t.id,t.persona_id,j.status FROM threads t JOIN reply_jobs j ON t.id=j.thread_id WHERE j.id=$1 FOR UPDATE OF t,j`, id).Scan(&thread, &person, &current)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConflict
		}
		if err != nil {
			return err
		}
		next, requeue, err := letters.AdminJobTransition(current, action)
		if err != nil {
			return ErrConflict
		}
		if _, err := tx.Exec(ctx, `UPDATE reply_jobs SET status=$2,attempt_count=0,lease_generation=lease_generation+1,lease_until=NULL,next_attempt_at=now(),last_error_code=NULL WHERE id=$1`, id, next); err != nil {
			return err
		}
		if !requeue {
			return nil
		}
		for _, sheet := range roster {
			if person == sheet.PersonaID {
				return Queue(ctx, tx, thread, sheet, at)
			}
		}
		return ErrConflict
	})
}

func (s Store) ListActiveJobs(ctx context.Context) ([]AdminJob, error) {
	rows, err := s.Pool.Query(ctx, `SELECT j.id::text,t.persona_id,t.user_id::text,j.status,j.last_error_code,j.next_attempt_at,j.attempt_count,j.deliver_at
FROM reply_jobs j JOIN threads t ON j.thread_id=t.id WHERE j.status NOT IN ('delivered','abandoned') ORDER BY j.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AdminJob])
}

func (s Store) JobInputCounts(ctx context.Context, refs []JobInputRef) (map[JobInputRef]int, error) {
	out := make(map[JobInputRef]int, len(refs))
	if len(refs) == 0 {
		return out, nil
	}
	seen := make(map[JobInputRef]struct{}, len(refs))
	jobIDs := make([]int64, 0, len(refs))
	threadIDs := make([]int64, 0, len(refs))
	for _, ref := range refs {
		if _, dup := seen[ref]; dup {
			continue
		}
		seen[ref] = struct{}{}
		jobIDs = append(jobIDs, ref.JobID)
		threadIDs = append(threadIDs, ref.ThreadID)
	}
	rows, err := s.Pool.Query(ctx, `SELECT i.job_id,i.thread_id,count(*)::int
FROM reply_job_inputs i JOIN (SELECT DISTINCT job_id,thread_id FROM unnest($1::bigint[],$2::bigint[]) AS u(job_id,thread_id)) AS q
ON i.job_id=q.job_id AND i.thread_id=q.thread_id
GROUP BY i.job_id,i.thread_id`, jobIDs, threadIDs)
	if err != nil {
		return nil, err
	}
	var ref JobInputRef
	var count int
	_, err = pgx.ForEachRow(rows, []any{&ref.JobID, &ref.ThreadID, &count}, func() error {
		out[ref] = count
		return nil
	})
	return out, err
}
