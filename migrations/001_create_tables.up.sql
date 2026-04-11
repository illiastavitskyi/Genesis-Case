

CREATE TABLE IF NOT EXISTS subscriptions (
    id INT  GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    repository TEXT NOT NULL,
    email TEXT NOT NULL,
    last_seen_tag TEXT NOT NULL DEFAULT '',
    confirmed BOOLEAN DEFAULT FALSE
	
);

CREATE TABLE IF NOT EXISTS tokens (
    id TEXT PRIMARY KEY,
    subscription_id INT references subscriptions(id) ON DELETE CASCADE
);