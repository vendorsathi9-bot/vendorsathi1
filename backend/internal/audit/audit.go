package audit

import (
	"context"
	"database/sql"
	"encoding/json"
)

type Logger struct{ DB *sql.DB }

func (l Logger) Log(ctx context.Context, actorUserID *string, actorType, action, entityType string, entityID *string, before, after any, reason, requestID string) error {
	if l.DB == nil {
		return nil
	}
	var beforeJSON, afterJSON []byte
	var err error
	if before != nil {
		beforeJSON, err = json.Marshal(before)
		if err != nil {
			return err
		}
	}
	if after != nil {
		afterJSON, err = json.Marshal(after)
		if err != nil {
			return err
		}
	}
	_, err = l.DB.ExecContext(ctx, `INSERT INTO audit_logs(actor_user_id, actor_type, action, entity_type, entity_id, before_data, after_data, reason, request_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,NULLIF($8,''),NULLIF($9,''))`,
		actorUserID, actorType, action, entityType, entityID, nullJSON(beforeJSON), nullJSON(afterJSON), reason, requestID)
	return err
}

func nullJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}
