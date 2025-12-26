-- Drop trigger
DROP TRIGGER IF EXISTS feature_change_trigger ON features;

-- Drop function
DROP FUNCTION IF EXISTS notify_event();