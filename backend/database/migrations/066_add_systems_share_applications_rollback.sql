-- Rollback 066: drop systems.share_applications
--
-- Applications go back to being visible only to whoever sees their system.

ALTER TABLE systems DROP COLUMN IF EXISTS share_applications;
