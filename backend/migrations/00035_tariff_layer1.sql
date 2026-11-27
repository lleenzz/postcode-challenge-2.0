-- +goose Up
CREATE TABLE tariff_layer1_rules (
    tariff_code text NOT NULL,
    tariff_version integer NOT NULL,
    fast_track_limit integer CHECK (fast_track_limit >= 0),
    minutes_per_fast_track integer NOT NULL CHECK (minutes_per_fast_track BETWEEN 0 AND 60),
    parcels_per_courier integer NOT NULL CHECK (parcels_per_courier BETWEEN 1 AND 5),
    source text NOT NULL,
    PRIMARY KEY (tariff_code, tariff_version),
    FOREIGN KEY (tariff_code, tariff_version) REFERENCES tariff_versions (code, version)
);

INSERT INTO tariff_layer1_rules VALUES
    ('start', 1, 2, 3, 1, '1.pdf, тарифы и Зелёные часы. Экономия времени — оценка прототипа.'),
    ('premium', 1, 6, 3, 5, '1.pdf, тарифы, Зелёные часы и Один курьер на всю стопку.'),
    ('family', 1, 10, 3, 1, '1.pdf, тарифы и Зелёные часы. Экономия времени — оценка прототипа.'),
    ('business', 1, NULL, 3, 1, '1.pdf, тарифы и партийный Fast-Track. Экономия времени — оценка прототипа.');

GRANT SELECT ON tariff_layer1_rules TO postpremium_api;

-- +goose Down
DROP TABLE tariff_layer1_rules;
