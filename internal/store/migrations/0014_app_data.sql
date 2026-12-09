-- Folder inside an app's container kept in a persistent volume across
-- deploys ('' = none). Only for apps in their own container.
ALTER TABLE apps ADD COLUMN data_path TEXT NOT NULL DEFAULT '';
