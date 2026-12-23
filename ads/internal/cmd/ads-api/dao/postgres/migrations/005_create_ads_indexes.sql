-- They match the order of the ads list, so that a page is read directly from the index instead of sorting every ad.
CREATE INDEX ads_created_at_id_idx ON ads (created_at DESC, id DESC);
CREATE INDEX ads_user_id_created_at_id_idx ON ads (user_id, created_at DESC, id DESC);
