create database otel if not exists;

use otel;

CREATE TABLE users if not exists (
    id BIGINT NOT NULL AUTO_INCREMENT,
    name VARCHAR(255) NOT NULL,
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


INSERT INTO users (name) VALUES 
('Alice'),
('Bob');
