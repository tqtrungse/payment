CREATE ROLE wallet_owner NOLOGIN; -- own tables/triggers/functions
CREATE ROLE wallet_role NOLOGIN; -- app runtime

\getenv wallet_deploy_password WALLET_DEPLOY_PASSWORD
CREATE ROLE wallet_deploy LOGIN PASSWORD :'wallet_deploy_password';

\getenv wallet_app_password WALLET_APP_PASSWORD
CREATE ROLE wallet_app LOGIN PASSWORD :'wallet_app_password';

GRANT wallet_owner TO wallet_deploy;  -- only deploy/migrate, DDL permission
GRANT wallet_role TO wallet_app;      -- only DML + EXECUTE

REVOKE CONNECT ON DATABASE wallet FROM PUBLIC;
GRANT CONNECT ON DATABASE wallet TO wallet_owner, wallet_role, wallet_deploy, wallet_app;