\set ON_ERROR_STOP on

-- Auth Service
\getenv auth_password AUTH_DB_PASSWORD
CREATE USER auth_user WITH PASSWORD :'auth_password';
CREATE DATABASE auth_db OWNER auth_user;

-- Match Service
\getenv match_password MATCH_DB_PASSWORD
CREATE USER match_user WITH PASSWORD :'match_password';
CREATE DATABASE match_db OWNER match_user;

-- Chat Service
\getenv chat_password CHAT_DB_PASSWORD
CREATE USER chat_user WITH PASSWORD :'chat_password';
CREATE DATABASE chat_db OWNER chat_user;

-- Profile Service
\getenv profile_password PROFILE_DB_PASSWORD
CREATE USER profile_user WITH PASSWORD :'profile_password';
CREATE DATABASE profile_db OWNER profile_user;

-- Event Service
\getenv event_password EVENT_DB_PASSWORD
CREATE USER event_user WITH PASSWORD :'event_password';
CREATE DATABASE event_db OWNER event_user;

-- Notification Service
\getenv notification_password NOTIFICATION_DB_PASSWORD
CREATE USER notification_user WITH PASSWORD :'notification_password';
CREATE DATABASE notification_db OWNER notification_user;

-- Moderation Service
\getenv moderation_password MODERATION_DB_PASSWORD
CREATE USER moderation_user WITH PASSWORD :'moderation_password';
CREATE DATABASE moderation_db OWNER moderation_user;

-- Restrict database access to owners and administrators.
REVOKE CONNECT ON DATABASE auth_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE match_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE chat_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE profile_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE event_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE notification_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE moderation_db FROM PUBLIC;

REVOKE CONNECT ON DATABASE postgres FROM PUBLIC;
REVOKE CONNECT ON DATABASE template1 FROM PUBLIC;
