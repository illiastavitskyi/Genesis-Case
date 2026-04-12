ALTER TABLE subscriptions ADD CONSTRAINT unique_email_repository UNIQUE (email, repository);
