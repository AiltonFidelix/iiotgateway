CREATE TABLE protocols (
    id INTEGER PRIMARY KEY,
    type VARCHAR(30) NOT NULL,                    -- Type of the protocol
    settings TEXT,                                -- Will be a JSON with settings
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE settings (
    id INTEGER PRIMARY KEY,
    active VARCHAR(1) DEFAULT 'N',
    cloud_protocol VARCHAR(30),
    edge_protocol VARCHAR(30),
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id INTEGER PRIMARY KEY,
    username TEXT,
    password TEXT,                          
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO users (id, username, password, created, updated) VALUES (1, 'admin', '7a819edb7b83634df71702372cdbfbb7a66278cf', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);