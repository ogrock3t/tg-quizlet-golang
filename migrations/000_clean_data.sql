-- Clean all data from tables to reset database
-- This migration should be applied manually if needed

TRUNCATE TABLE answers CASCADE;
TRUNCATE TABLE questions CASCADE;

-- Reset sequences
ALTER SEQUENCE questions_id_seq RESTART WITH 1;
ALTER SEQUENCE answers_id_seq RESTART WITH 1;
