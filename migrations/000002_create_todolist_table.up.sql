CREATE TABLE IF NOT EXISTS todolist (
    listid BIGSERIAL PRIMARY KEY,
    listname VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    userid BIGINT NOT NULL,
    CONSTRAINT fk_todolist_user FOREIGN KEY (userid) REFERENCES users(userid) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_todolist_userid ON todolist(userid);
