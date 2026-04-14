-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_date_updated()
RETURNS trigger AS $$
BEGIN
  NEW.date_updated = CURRENT_TIMESTAMP;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;


CREATE TRIGGER trg_practical_areas_date_updated
BEFORE UPDATE ON public.practical_areas
FOR EACH ROW
EXECUTE FUNCTION set_date_updated();



-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
