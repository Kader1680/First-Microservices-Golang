CREATE TABLE IF NOT EXISTS notifications (
    id BIGINT PRIMARY KEY NOT NULL,
    user_id BIGINT NOT NULL,
    order_id UUID,
    channel VARCHAR(20) NOT NULL DEFAULT 'EMAIL',
    message TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at TIMESTAMPTZ
);

CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_status ON notifications(status);