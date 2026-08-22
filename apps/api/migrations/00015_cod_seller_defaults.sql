-- Ensure sellers created after COD rollout receive a usable conservative limit.

-- +goose Up
-- +goose StatementBegin
alter table sellers alter column cod_enabled set default true;
alter table sellers alter column cod_ceiling_paisa set default 10000000;
update sellers set cod_enabled = true where not cod_enabled;
update sellers set cod_ceiling_paisa = 10000000 where cod_ceiling_paisa = 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table sellers alter column cod_enabled set default false;
alter table sellers alter column cod_ceiling_paisa set default 0;
-- +goose StatementEnd
