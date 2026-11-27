-- +goose Up
CREATE TABLE tariff_versions (
    code text NOT NULL,
    version integer NOT NULL CHECK (version > 0),
    name text NOT NULL,
    audience text NOT NULL CHECK (audience IN ('b2c', 'family', 'b2b')),
    price_kopecks bigint NOT NULL CHECK (price_kopecks > 0),
    base_budget_kopecks bigint NOT NULL CHECK (base_budget_kopecks >= 0),
    extra_budget_kopecks bigint NOT NULL CHECK (extra_budget_kopecks >= 0),
    included_seats integer NOT NULL CHECK (included_seats > 0),
    extra_seat_price_kopecks bigint CHECK (extra_seat_price_kopecks > 0),
    category_limit integer NOT NULL CHECK (category_limit BETWEEN 1 AND 6),
    net_revenue_bps integer NOT NULL CHECK (net_revenue_bps BETWEEN 1 AND 10000),
    reserve_bps integer NOT NULL CHECK (reserve_bps BETWEEN 0 AND 10000),
    account_cost_kopecks bigint NOT NULL CHECK (account_cost_kopecks >= 0),
    is_assumption boolean NOT NULL DEFAULT true,
    PRIMARY KEY (code, version),
    CHECK (
        base_budget_kopecks <= floor(price_kopecks::numeric * net_revenue_bps
            * (10000 - reserve_bps) / 100000000) - account_cost_kopecks
        AND base_budget_kopecks < floor(price_kopecks::numeric * net_revenue_bps
            / 10000) - account_cost_kopecks
    )
);

INSERT INTO tariff_versions (
    code, version, name, audience, price_kopecks, base_budget_kopecks,
    extra_budget_kopecks, included_seats, extra_seat_price_kopecks,
    category_limit, net_revenue_bps, reserve_bps, account_cost_kopecks
) VALUES
    ('start',   1, 'Старт',   'b2c',     2900,  1500,   4500, 1, NULL, 1, 8000, 2000,  300),
    ('premium', 1, 'Премиум', 'b2c',     9900,  5500,  14500, 1, NULL, 2, 8000, 2000,  800),
    ('family',  1, 'Семья',   'family', 16900,  9500,  25500, 5, 3900, 3, 8000, 2000, 1200),
    ('business',1, 'Бизнес',  'b2b',   125000, 74000, 176000, 5,20000, 3, 8000, 2000, 6000);

CREATE TABLE tariff_categories (
    code text PRIMARY KEY,
    name text NOT NULL,
    available_to_business boolean NOT NULL
);

INSERT INTO tariff_categories VALUES
    ('shipping_packaging', 'Отправления и упаковка', true),
    ('pickup_storage', 'Получение и хранение', true),
    ('courier_delivery', 'Курьер и доставка', true),
    ('protection_returns', 'Защита и возвраты', true),
    ('press_documents_goods', 'Пресса, документы и товары', true),
    ('cashback', 'Почта.Бонус+', false);

GRANT SELECT ON tariff_versions, tariff_categories TO postpremium_api;

-- +goose Down
DROP TABLE tariff_categories;
DROP TABLE tariff_versions;
