-- M1 migration scaffold. Implement from db.dbml and system-design.md.
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS tokens;
DROP TABLE IF EXISTS invitations;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS organizations;
DROP TYPE IF EXISTS token_purpose;
DROP TYPE IF EXISTS user_role;