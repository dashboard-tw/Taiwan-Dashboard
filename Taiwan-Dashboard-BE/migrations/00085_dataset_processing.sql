-- +goose Up

-- processing：資料來源處理中，排程不抓取，前端顯示「資料來源處理中」
ALTER TABLE app.dataset DROP CONSTRAINT dataset_status_check;
ALTER TABLE app.dataset ADD CONSTRAINT dataset_status_check
    CHECK (status IN ('pending', 'ok', 'stale', 'error', 'processing'));

-- +goose Down
UPDATE app.dataset SET status = 'ok' WHERE status = 'processing';
ALTER TABLE app.dataset DROP CONSTRAINT dataset_status_check;
ALTER TABLE app.dataset ADD CONSTRAINT dataset_status_check
    CHECK (status IN ('pending', 'ok', 'stale', 'error'));
