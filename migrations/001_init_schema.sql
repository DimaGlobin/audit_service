CREATE TABLE event_types (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    login VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_login ON users(login);
CREATE INDEX idx_users_is_active ON users(is_active);

CREATE TABLE servers (
    id SERIAL PRIMARY KEY,
    address VARCHAR(255) NOT NULL UNIQUE,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_servers_address ON servers(address);
CREATE INDEX idx_servers_is_active ON servers(is_active);

CREATE TABLE events (
    id BIGSERIAL PRIMARY KEY,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    user_id INTEGER NOT NULL,
    event_type_id INTEGER NOT NULL,
    server_id INTEGER NOT NULL,
    info JSONB NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_events_user 
        FOREIGN KEY (user_id) 
        REFERENCES users(id) 
        ON DELETE RESTRICT,
    
    CONSTRAINT fk_events_event_type 
        FOREIGN KEY (event_type_id) 
        REFERENCES event_types(id) 
        ON DELETE RESTRICT,
    
    CONSTRAINT fk_events_server 
        FOREIGN KEY (server_id) 
        REFERENCES servers(id) 
        ON DELETE RESTRICT
);

CREATE INDEX idx_events_timestamp ON events(timestamp DESC);
CREATE INDEX idx_events_user_id ON events(user_id);
CREATE INDEX idx_events_event_type_id ON events(event_type_id);
CREATE INDEX idx_events_server_id ON events(server_id);
CREATE INDEX idx_events_created_at ON events(created_at DESC);
CREATE INDEX idx_events_info ON events USING GIN (info);
CREATE INDEX idx_events_info_resource_type ON events ((info->>'resource_type'));
CREATE INDEX idx_events_info_resource_id ON events ((info->>'resource_id'));
CREATE INDEX idx_events_user_timestamp ON events(user_id, timestamp DESC);
CREATE INDEX idx_events_type_timestamp ON events(event_type_id, timestamp DESC);

INSERT INTO event_types (name, description) VALUES
    ('CREATE', 'Resource creation event'),
    ('UPDATE', 'Resource update event'),
    ('DELETE', 'Resource deletion event'),
    ('LOGIN', 'User login event'),
    ('LOGOUT', 'User logout event');

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_servers_updated_at
    BEFORE UPDATE ON servers
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE VIEW events_detailed AS
SELECT 
    e.id AS event_id,
    e.timestamp,
    u.login AS user_login,
    u.name AS user_name,
    et.name AS event_type,
    s.address AS server_address,
    e.info,
    e.created_at
FROM events e
JOIN users u ON e.user_id = u.id
JOIN event_types et ON e.event_type_id = et.id
JOIN servers s ON e.server_id = s.id;

