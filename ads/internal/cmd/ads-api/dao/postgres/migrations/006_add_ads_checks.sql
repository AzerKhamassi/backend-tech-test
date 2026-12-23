-- Last line of defence behind the validation of the API, for anything else writing to the table.
-- NOT VALID only checks new rows: ads created before the API validated them may break these rules.
ALTER TABLE ads
    ADD CONSTRAINT ads_title_not_blank CHECK (btrim(title) <> '') NOT VALID,
    ADD CONSTRAINT ads_price_not_negative CHECK (price_cents >= 0) NOT VALID;
