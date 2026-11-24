-- +goose Up
ALTER TABLE companies ADD COLUMN demo_code text UNIQUE;

CREATE TABLE plans (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    price_kopecks bigint NOT NULL CHECK (price_kopecks >= 0),
    is_assumption boolean NOT NULL DEFAULT true
);

CREATE TABLE bonuses (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    details jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(details) = 'object'),
    is_assumption boolean NOT NULL DEFAULT true
);

-- +goose Down
DROP TABLE bonuses;
DROP TABLE plans;
ALTER TABLE companies DROP COLUMN demo_code;
