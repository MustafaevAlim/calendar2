CREATE TABLE IF NOT EXISTS events(
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    text_event TEXT,
    sent BOOLEAN,
    notification_time TIMESTAMP WITH TIME ZONE,
    date_event TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL
);


CREATE INDEX idx_events_id ON events(id);
CREATE INDEX idx_events_user_id ON events(user_id);

