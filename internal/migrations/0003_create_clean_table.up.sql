CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS subscriptions (
     id SERIAL PRIMARY KEY NOT NULL,
     user_id UUID NOT NULL,
     name TEXT NOT NULL,
     amount NUMERIC(10,2) NOT NULL,
     date_start DATE NOT NULL,
     date_end DATE,
     created_at TIMESTAMP DEFAULT now(),
     updated_at TIMESTAMP DEFAULT now()
);
