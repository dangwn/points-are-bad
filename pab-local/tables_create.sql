CREATE TABLE users (
    user_id VARCHAR(36) PRIMARY KEY,
    username VARCHAR(30) UNIQUE NOT NULL,
    phone_number VARCHAR(32) UNIQUE NOT NULL,
    hashed_password VARCHAR(255) NOT NULL,
    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    points INTEGER NOT NULL DEFAULT 0,
    correct_scores INTEGER NOT NULL DEFAULT 0,
    largest_error INTEGER NOT NULL DEFAULT 0,
    position INTEGER DEFAULT NULL
);

CREATE INDEX idx_users_points ON users (points);
CREATE INDEX idx_users_correct_scores ON users (correct_scores);
CREATE INDEX idx_users_largest_error ON users (largest_error);
CREATE INDEX idx_users_position ON users (position);

INSERT INTO users (
    user_id,
    username,
    phone_number,
    hashed_password,
    is_admin
) VALUES (
    '00000000-0000-0000-0000-000000000001',
    'admin',
    '447700900000',
    '$2a$10$qvUWByDc/slaJk747IvD7u9nl76imUuHoFy0EZ5Sp4pwGJar24RFi', -- `password`
    TRUE
)
ON CONFLICT (phone_number) DO NOTHING;


CREATE TABLE matches (
    match_id VARCHAR(36) PRIMARY KEY,
    match_datetime_utc TIMESTAMPTZ NOT NULL,
    match_day INTEGER NOT NULL DEFAULT -1,
    home VARCHAR(64) NOT NULL,
    away VARCHAR(64) NOT NULL,
    home_goals INTEGER DEFAULT NULL,
    away_goals INTEGER DEFAULT NULL,
    can_have_penalties BOOLEAN NOT NULL DEFAULT FALSE,
    penalties BOOLEAN DEFAULT NULL
);

CREATE INDEX idx_matches_match_datetime_utc ON matches (match_datetime_utc);


CREATE TABLE predictions (
    prediction_id VARCHAR(36) PRIMARY KEY,
    home_goals INTEGER DEFAULT NULL,
    away_goals INTEGER DEFAULT NULL,
    penalties BOOLEAN DEFAULT NULL,
    user_id VARCHAR(36),
    match_id VARCHAR(36),
    FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE ON UPDATE CASCADE,
    FOREIGN KEY (match_id) REFERENCES matches(match_id) ON DELETE CASCADE ON UPDATE CASCADE
);


CREATE TABLE teams (
    team_id VARCHAR(36) PRIMARY KEY,
    team_name VARCHAR(64) UNIQUE NOT NULL,
    atk_strength DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (atk_strength >= 0),
    def_strength DOUBLE PRECISION NOT NULL DEFAULT 0 CHECK (def_strength >= 0)
);
