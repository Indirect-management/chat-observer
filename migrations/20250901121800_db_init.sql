-- +goose Up
-- +goose StatementBegin

CREATE TABLE webhook
(
    id   text not null,
    text text not null
);

-- +goose StatementEnd
