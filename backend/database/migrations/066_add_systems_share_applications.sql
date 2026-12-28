-- Migration 066: add systems.share_applications
--
-- When set by whoever manages the system, the applications running on it are
-- visible, read-only, to the hierarchy of the organization each one is
-- assigned to (a hosted service sold to organizations that do not manage the
-- system, such as NethVoice SaaS on a shared cluster). FALSE keeps the
-- applications visible only to whoever sees the system.

ALTER TABLE systems ADD COLUMN IF NOT EXISTS share_applications BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN systems.share_applications IS 'TRUE = the applications on this system are visible, read-only, to the hierarchy of the organization they are assigned to';
