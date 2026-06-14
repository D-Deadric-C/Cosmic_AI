drop table if exists usage_daily;
drop table if exists audit_logs;
drop table if exists agent_steps;
drop table if exists agent_runs;
drop table if exists memories;
drop table if exists document_chunks;
drop table if exists documents;
drop table if exists collections;
drop table if exists prompt_templates;
drop table if exists message_usage;
drop table if exists messages;
drop table if exists chats;
drop table if exists chat_folders;
drop table if exists providers;
drop table if exists workspace_members;
drop table if exists workspaces;
drop table if exists organizations;
drop table if exists users;

drop function if exists set_updated_at();

drop type if exists run_status;
drop type if exists memory_scope;
drop type if exists document_status;
drop type if exists message_role;
drop type if exists member_role;
drop type if exists provider_kind;
