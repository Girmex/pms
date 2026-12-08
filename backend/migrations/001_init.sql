-- PostgreSQL Schema for Project Management System (refactored from CodeIgniter MySQL schema)

CREATE TABLE IF NOT EXISTS groups (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    description VARCHAR(100) NOT NULL
);

INSERT INTO groups (id, name, description) VALUES
    (1, 'admin', 'Administrator'),
    (2, 'members', 'General User'),
    (3, 'client', 'Clients')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    ip_address VARCHAR(45) NOT NULL DEFAULT '127.0.0.1',
    username VARCHAR(100),
    password VARCHAR(255) NOT NULL,
    email VARCHAR(254) NOT NULL UNIQUE,
    activation_selector VARCHAR(255) UNIQUE,
    activation_code VARCHAR(255),
    forgotten_password_selector VARCHAR(255) UNIQUE,
    forgotten_password_code VARCHAR(255),
    forgotten_password_time BIGINT,
    remember_selector VARCHAR(255) UNIQUE,
    remember_code VARCHAR(255),
    created_on BIGINT NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW())::BIGINT,
    last_login BIGINT,
    active SMALLINT NOT NULL DEFAULT 1,
    first_name VARCHAR(50),
    last_name VARCHAR(50),
    company VARCHAR(100),
    phone VARCHAR(30),
    profile TEXT
);

CREATE TABLE IF NOT EXISTS users_groups (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    group_id INT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    UNIQUE(user_id, group_id)
);

CREATE TABLE IF NOT EXISTS login_attempts (
    id SERIAL PRIMARY KEY,
    ip_address VARCHAR(45) NOT NULL,
    login VARCHAR(100) NOT NULL,
    time BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS date_formats (
    id SERIAL PRIMARY KEY,
    format TEXT NOT NULL,
    js_format TEXT NOT NULL,
    description TEXT NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO date_formats (id, format, js_format, description) VALUES
    (1, 'd-m-Y', 'DD-MM-YYYY', 'd-m-Y (18-05-2020)'),
    (2, 'm-d-Y', 'MM-DD-YYYY', 'm-d-Y (05-18-2020)'),
    (3, 'Y-m-d', 'YYYY-MM-DD', 'Y-m-d (2020-05-18)'),
    (4, 'd.m.Y', 'DD.MM.YYYY', 'd.m.Y (18.05.2020)'),
    (5, 'm.d.Y', 'MM.DD.YYYY', 'm.d.Y (05.18.2020)'),
    (6, 'Y.m.d', 'YYYY.MM.DD', 'Y.m.d (2020.05.18)'),
    (7, 'd/m/Y', 'DD/MM/YYYY', 'd/m/Y (18/05/2020)'),
    (8, 'm/d/Y', 'MM/DD/YYYY', 'm/d/Y (05/18/2020)'),
    (9, 'Y/m/d', 'YYYY/MM/DD', 'Y/m/d (2020/05/18)'),
    (10, 'd-M-Y', 'DD-MMM-YYYY', 'd-M-Y (18-May-2020)'),
    (11, 'd/M/Y', 'DD/MMM/YYYY', 'd/M/Y (18/May/2020)'),
    (12, 'd.M.Y', 'DD.MMM.YYYY', 'd.M.Y (18.May.2020)'),
    (13, 'd M Y', 'DD MMM YYYY', 'd M Y (18 May 2020)')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS time_formats (
    id SERIAL PRIMARY KEY,
    format TEXT NOT NULL,
    js_format TEXT NOT NULL,
    description TEXT NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO time_formats (id, format, js_format, description) VALUES
    (1, 'h:i A', 'hh:mm A', '12 Hour'),
    (2, 'H:i', 'H:mm', '24 Hour')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS email_templates (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    subject TEXT NOT NULL,
    message TEXT NOT NULL,
    variables TEXT NOT NULL
);

INSERT INTO email_templates (id, name, subject, message, variables) VALUES
    (1, 'new_user_registration', 'Welcome', '<p>Welcome to {COMPANY_NAME}, This is an automatically generated email to inform you. Below are the credentials for your work dashboard.</p><p>Login credentials</p><p>Email: {LOGIN_EMAIL}</p><p>Password: {LOGIN_PASSWORD}</p><p><a href="{DASHBOARD_URL}">Login Now</a></p>', '{COMPANY_NAME}, {DASHBOARD_URL}, {LOGO_URL}, {LOGIN_EMAIL}, {LOGIN_PASSWORD}'),
    (2, 'forgot_password', 'Reset password', '<p>Hello,</p><p>A password reset request has been created for your account.</p><p>Please click on the following link to reset your password: {RESET_PASSWORD_LINK}</p>', '{COMPANY_NAME}, {DASHBOARD_URL}, {LOGO_URL}, {RESET_PASSWORD_LINK}'),
    (3, 'email_verification', 'Confirm your email address', '<p>Welcome to {COMPANY_NAME},</p><p>Please confirm your email to activate your account.</p><p>Please click on the following link to confirm your email address: {EMAIL_CONFIRMATION_LINK}</p>', '{COMPANY_NAME}, {DASHBOARD_URL}, {LOGO_URL}, {EMAIL_CONFIRMATION_LINK}'),
    (4, 'new_project', 'New project assigned', '<p>Hello,</p><p>New project {PROJECT_TITLE} is assigned to you.</p>', '{COMPANY_NAME}, {DASHBOARD_URL}, {LOGO_URL}, {PROJECT_TITLE}, {PROJECT_DESCRIPTION}, {STARTING_DATE}, {ENDING_DATE}, {BUDGET}, {PROJECT_URL}'),
    (5, 'new_task', 'New task assigned', '<p>Hello,</p><p>New task {TASK_TITLE} is assigned to you.</p>', '{COMPANY_NAME}, {DASHBOARD_URL}, {LOGO_URL}, {TASK_TITLE}, {TASK_DESCRIPTION}, {STARTING_DATE}, {DUE_DATE}, {TASK_URL}'),
    (6, 'new_meeting', 'New meeting scheduled', '<p>Hello,</p><p>New meeting {MEETING_TITLE} is scheduled.</p>', '{COMPANY_NAME}, {DASHBOARD_URL}, {LOGO_URL}, {MEETING_TITLE}, {STARTING_DATE_AND_TIME}, {DURATION}, {MEETING_URL}'),
    (7, 'new_invoice', 'New invoice received', '<p>Hello,</p><p>New invoice {INVOICE_NUMBER} received.</p>', '{COMPANY_NAME}, {DASHBOARD_URL}, {LOGO_URL}, {INVOICE_URL}, {INVOICE_NUMBER}, {INVOICE_AMOUNT}, {INVOICE_DATE}, {INVOICE_DUE_DATE}'),
    (8, 'new_estimate', 'New estimate received', '<p>Hello,</p><p>New estimate {ESTIMATE_NUMBER} received.</p>', '{COMPANY_NAME}, {DASHBOARD_URL}, {LOGO_URL}, {ESTIMATE_URL}, {ESTIMATE_NUMBER}, {ESTIMATE_AMOUNT}, {ESTIMATE_DATE}, {ESTIMATE_DUE_DATE}')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS settings (
    id SERIAL PRIMARY KEY,
    type TEXT NOT NULL UNIQUE,
    value TEXT,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO settings (type, value) VALUES
    ('general', '{"company_name":"TimWork PMS","footer_text":"TimWork PMS - All Rights Reserved","google_analytics":"","currency_code":"ETB","currency_symbol":"Br ","mysql_timezone":"+00:00","php_timezone":"UTC","date_format":"d M Y","time_format":"h:i A","date_format_js":"DD MMM YYYY","time_format_js":"hh:mm A","file_upload_format":"jpg|png|jpeg|zip|doc|docx|pdf|txt","default_language":"english","full_logo":"","half_logo":"","favicon":"","email_activation":"0","theme_color":"#e52165"}'),
    ('email', '{"smtp_host":"","smtp_port":"587","smtp_username":"","smtp_password":"","smtp_encryption":"tls","email_library":"smtp","from_email":""}'),
    ('payment', '{"chapa_public_key":"","chapa_secret_key":"","telebirr_app_id":"","telebirr_app_key":"","telebirr_short_code":"","telebirr_merchant_name":"TimWork PMS","offline_bank_transfer":"1","bank_details":"Bank / Receipt Transfer Instructions\nBank Name: Commercial Bank of Ethiopia\nAccount Name: TimWork PMS\nAccount Number: 1000123456789\nTelebirr Merchant Code: 123456"}'),
    ('permissions', '{"project_view":1,"project_create":1,"project_edit":1,"project_delete":1,"task_view":1,"task_create":1,"task_edit":1,"task_delete":1,"user_view":1,"client_view":1,"setting_view":0,"setting_update":0,"todo_view":1,"notes_view":1,"chat_view":1,"chat_delete":1,"team_members_and_client_can_chat":1,"task_status":1,"project_budget":1,"gantt_view":1,"gantt_edit":1,"calendar_view":1,"meetings_view":1,"meetings_create":1,"meetings_edit":1,"meetings_delete":1,"lead_view":1,"lead_create":1,"lead_edit":1,"lead_delete":1,"estimate_view":1,"estimate_create":1,"estimate_edit":1,"estimate_delete":0,"expense_view":1,"expense_create":1,"expense_edit":0,"expense_delete":0}'),
    ('clients_permissions', '{"project_view":1,"project_create":0,"project_edit":0,"project_delete":0,"task_view":1,"task_create":0,"task_edit":0,"task_delete":0,"user_view":1,"client_view":0,"setting_view":0,"setting_update":0,"todo_view":1,"notes_view":1,"chat_view":1,"chat_delete":1,"team_members_and_client_can_chat":1,"task_status":0,"project_budget":1,"gantt_view":1,"gantt_edit":0,"calendar_view":1,"meetings_view":1,"meetings_create":0,"meetings_edit":0,"meetings_delete":0,"lead_view":0,"lead_create":0,"lead_edit":0,"lead_delete":0,"estimate_view":1,"estimate_create":0,"estimate_edit":0,"estimate_delete":0,"expense_view":0,"expense_create":0,"expense_edit":0,"expense_delete":0}'),
    ('system_version', '6.0'),
    ('company_1', '{"company_name":"TimWork PMS","address":"1600 Amphitheatre Parkway","city":"Mountain View","state":"California","country":"United States","zip_code":"94039"}'),
    ('maintenance_mode', '{"maintenance_mode":0}'),
    ('custom_code', '{"header_code":"","footer_code":""}'),
    ('livechat', '{"livechat":"","enable_on_landing_page_frontend":0,"enable_on_dashboard_backend":0}')
ON CONFLICT (type) DO NOTHING;

CREATE TABLE IF NOT EXISTS languages (
    id SERIAL PRIMARY KEY,
    language TEXT NOT NULL UNIQUE,
    short_code VARCHAR(256) NOT NULL DEFAULT 'en',
    active INT NOT NULL DEFAULT 0,
    status INT NOT NULL DEFAULT 1,
    translations JSONB NOT NULL DEFAULT '{}'::jsonb,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO languages (id, language, short_code, active, status, translations) VALUES
    (1, 'english', 'en', 0, 1, '{"dashboard":"Dashboard","projects":"Projects","tasks":"Tasks","video_meetings":"Video Meetings","clients":"Clients","leads":"Leads","finance":"Finance","payments":"Payments","expenses":"Expenses","sales":"Sales","invoices":"Invoices","estimates":"Estimates","products":"Products","taxes":"Taxes","team_members":"Team Members","chat":"Chat","timesheet":"Timesheet","gantt":"Gantt","calendar":"Calendar","todo":"ToDo","notes":"Notes","leaves":"Leaves","attendance":"Attendance","broadcast_mail":"Broadcast Mail","reports":"Reports","settings":"Settings","profile":"Profile","company":"Company","logout":"Logout","notifications":"Notifications","project_statistics":"Project Statistics","tasks_statistics":"Tasks Statistics","project_status":"Project Status","tasks_status":"Tasks Status","sign_in":"Sign in to your workspace","email":"Email","password":"Password","login":"Login"}'),
    (2, 'amharic', 'am', 0, 1, '{"dashboard":"ዳሽቦርድ","projects":"ፕሮጀክቶች","tasks":"ተግባራት","video_meetings":"የቪዲዮ ስብሰባዎች","clients":"ደንበኞች","leads":"ሊዶች","finance":"ፋይናንስ","payments":"ክፍያዎች","expenses":"ወጪዎች","sales":"ሽያጭ","invoices":"ደረሰኞች","estimates":"ግምቶች","products":"ምርቶች","taxes":"ግብር","team_members":"የቡድን አባላት","chat":"ውይይት","timesheet":"የሰዓት መመዝገቢያ","gantt":"ጋንት","calendar":"የቀን መቁጠሪያ","todo":"የሚሰሩ","notes":"ማስታወሻዎች","leaves":"ፈቃዶች","attendance":"መገኘት","broadcast_mail":"የጅምላ ኢሜይል","reports":"ሪፖርቶች","settings":"ቅንብሮች","profile":"መገለጫ","company":"ኩባንያ","logout":"ውጣ","notifications":"ማሳወቂያዎች","project_statistics":"የፕሮጀክት ስታቲስቲክስ","tasks_statistics":"የተግባር ስታቲስቲክስ","project_status":"የፕሮጀክት ሁኔታ","tasks_status":"የተግባር ሁኔታ","sign_in":"ወደ ስራ ቦታዎ ይግቡ","email":"ኢሜይል","password":"የይለፍ ቃል","login":"ግባ"}')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS project_status (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    class TEXT NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO project_status (id, title, class) VALUES
    (1, 'Not Started', 'danger'),
    (2, 'On Going', 'info'),
    (3, 'Finished', 'success')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS task_status (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    class TEXT NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO task_status (id, title, class) VALUES
    (1, 'Todo', 'info'),
    (2, 'In Progress', 'warning'),
    (3, 'In Review', 'info'),
    (4, 'Completed', 'success')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS priorities (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    class TEXT NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO priorities (id, title, class) VALUES
    (1, 'Low', 'info'),
    (2, 'Medium', 'warning'),
    (3, 'High', 'danger')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS projects (
    id SERIAL PRIMARY KEY,
    client_id INT REFERENCES users(id) ON DELETE SET NULL,
    created_by INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    starting_date DATE NOT NULL,
    ending_date DATE NOT NULL,
    status INT NOT NULL DEFAULT 1 REFERENCES project_status(id),
    budget NUMERIC(14,2) DEFAULT 0,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS project_users (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    project_id INT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, project_id)
);

CREATE TABLE IF NOT EXISTS tasks (
    id SERIAL PRIMARY KEY,
    project_id INT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    created_by INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    starting_date DATE,
    due_date DATE NOT NULL,
    priority INT NOT NULL DEFAULT 2 REFERENCES priorities(id),
    status INT NOT NULL DEFAULT 1 REFERENCES task_status(id),
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS task_users (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    task_id INT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, task_id)
);

CREATE TABLE IF NOT EXISTS timesheet (
    id SERIAL PRIMARY KEY,
    project_id INT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    task_id INT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    note TEXT NOT NULL DEFAULT '',
    starting_time TIMESTAMPTZ,
    ending_time TIMESTAMPTZ,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS attendance (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    note TEXT NOT NULL DEFAULT '',
    check_in TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    check_out TIMESTAMPTZ,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS leaves (
    id SERIAL PRIMARY KEY,
    leave_reason TEXT NOT NULL,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    leave_days INT NOT NULL,
    starting_date DATE NOT NULL,
    ending_date DATE NOT NULL,
    status INT NOT NULL DEFAULT 0,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS leads (
    id SERIAL PRIMARY KEY,
    created_by INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company TEXT NOT NULL,
    value TEXT NOT NULL DEFAULT '0',
    source TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    mobile TEXT NOT NULL DEFAULT '',
    assigned INT REFERENCES users(id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'new',
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    price NUMERIC(14,2) NOT NULL DEFAULT 0,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS taxes (
    id SERIAL PRIMARY KEY,
    saas_id INT NOT NULL DEFAULT 1,
    title TEXT NOT NULL,
    tax NUMERIC(8,2) NOT NULL DEFAULT 0,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS invoices (
    id SERIAL PRIMARY KEY,
    created_by INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    from_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    items_id TEXT NOT NULL DEFAULT '',
    products_id TEXT NOT NULL DEFAULT '',
    amount NUMERIC(14,2) NOT NULL DEFAULT 0,
    note TEXT NOT NULL DEFAULT '',
    status INT NOT NULL DEFAULT 0,
    tax TEXT NOT NULL DEFAULT '',
    invoice_date DATE NOT NULL,
    due_date DATE NOT NULL,
    payment_type TEXT NOT NULL DEFAULT '',
    payment_date DATE,
    type VARCHAR(100) NOT NULL DEFAULT 'invoice',
    receipt TEXT,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS expenses (
    id SERIAL PRIMARY KEY,
    description TEXT NOT NULL,
    date DATE NOT NULL,
    amount NUMERIC(14,2) NOT NULL DEFAULT 0,
    team_member_id INT REFERENCES users(id) ON DELETE SET NULL,
    client_id INT REFERENCES users(id) ON DELETE SET NULL,
    project_id INT REFERENCES projects(id) ON DELETE SET NULL,
    receipt TEXT NOT NULL DEFAULT '',
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS meetings (
    id SERIAL PRIMARY KEY,
    created_by INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    duration INT NOT NULL DEFAULT 30,
    title TEXT NOT NULL,
    users TEXT NOT NULL DEFAULT '',
    status INT NOT NULL DEFAULT 0,
    starting_date_and_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS messages (
    id SERIAL PRIMARY KEY,
    type TEXT NOT NULL,
    from_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_id INT NOT NULL,
    message TEXT NOT NULL,
    is_read INT NOT NULL DEFAULT 0,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS media_files (
    id SERIAL PRIMARY KEY,
    type TEXT NOT NULL,
    type_id INT NOT NULL,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    file_name TEXT NOT NULL,
    file_type TEXT NOT NULL DEFAULT '',
    file_size TEXT NOT NULL DEFAULT '0',
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS notifications (
    id SERIAL PRIMARY KEY,
    notification TEXT NOT NULL,
    type TEXT NOT NULL,
    type_id INT NOT NULL DEFAULT 0,
    from_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    is_read INT NOT NULL DEFAULT 0,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS broadcast (
    id SERIAL PRIMARY KEY,
    from_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_whom TEXT NOT NULL,
    subject TEXT NOT NULL,
    msg TEXT NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS notes (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS todo (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    todo TEXT NOT NULL,
    due_date DATE,
    done INT NOT NULL DEFAULT 0,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Keep sequences synchronized with seeded IDs
SELECT setval(pg_get_serial_sequence('groups', 'id'), COALESCE((SELECT MAX(id) FROM groups), 1));
SELECT setval(pg_get_serial_sequence('date_formats', 'id'), COALESCE((SELECT MAX(id) FROM date_formats), 1));
SELECT setval(pg_get_serial_sequence('time_formats', 'id'), COALESCE((SELECT MAX(id) FROM time_formats), 1));
SELECT setval(pg_get_serial_sequence('email_templates', 'id'), COALESCE((SELECT MAX(id) FROM email_templates), 1));
SELECT setval(pg_get_serial_sequence('languages', 'id'), COALESCE((SELECT MAX(id) FROM languages), 1));
SELECT setval(pg_get_serial_sequence('project_status', 'id'), COALESCE((SELECT MAX(id) FROM project_status), 1));
SELECT setval(pg_get_serial_sequence('task_status', 'id'), COALESCE((SELECT MAX(id) FROM task_status), 1));
SELECT setval(pg_get_serial_sequence('priorities', 'id'), COALESCE((SELECT MAX(id) FROM priorities), 1));

-- Helpful indexes
CREATE INDEX IF NOT EXISTS idx_projects_client ON projects(client_id);
CREATE INDEX IF NOT EXISTS idx_tasks_project ON tasks(project_id);
CREATE INDEX IF NOT EXISTS idx_timesheet_user ON timesheet(user_id);
CREATE INDEX IF NOT EXISTS idx_attendance_user ON attendance(user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_to ON notifications(to_id, is_read);
CREATE INDEX IF NOT EXISTS idx_messages_type_to ON messages(type, to_id, from_id);
CREATE INDEX IF NOT EXISTS idx_invoices_type_to ON invoices(type, to_id);

-- Construction BOQ, milestone billing, and site expense extensions
ALTER TABLE products ADD COLUMN IF NOT EXISTS unit VARCHAR(50) NOT NULL DEFAULT 'pcs';
ALTER TABLE products ADD COLUMN IF NOT EXISTS category VARCHAR(50) NOT NULL DEFAULT 'Material';
ALTER TABLE products ADD COLUMN IF NOT EXISTS unit_cost NUMERIC(14,2) NOT NULL DEFAULT 0;

ALTER TABLE invoices ADD COLUMN IF NOT EXISTS project_id INT REFERENCES projects(id) ON DELETE SET NULL;
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS title TEXT NOT NULL DEFAULT '';
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS line_items JSONB NOT NULL DEFAULT '[]'::jsonb;
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS overhead_pct NUMERIC(8,2) NOT NULL DEFAULT 0;
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS retention_pct NUMERIC(8,2) NOT NULL DEFAULT 0;
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS paid_amount NUMERIC(14,2) NOT NULL DEFAULT 0;
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS milestone_pct NUMERIC(8,2) NOT NULL DEFAULT 100;
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS source_estimate_id INT;

ALTER TABLE expenses ADD COLUMN IF NOT EXISTS category VARCHAR(50) NOT NULL DEFAULT 'Material';
ALTER TABLE expenses ADD COLUMN IF NOT EXISTS status INT NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS idx_invoices_project ON invoices(project_id);
CREATE INDEX IF NOT EXISTS idx_expenses_project ON expenses(project_id);

-- Dynamic multi-role support
ALTER TABLE groups ADD COLUMN IF NOT EXISTS is_admin BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE groups ADD COLUMN IF NOT EXISTS is_system BOOLEAN NOT NULL DEFAULT FALSE;
UPDATE groups SET is_admin = TRUE, is_system = TRUE, description = 'Super Admin' WHERE id = 1;
UPDATE groups SET is_system = TRUE, description = 'Team Member' WHERE id = 2 AND (description = 'General User' OR description = '');
UPDATE groups SET is_system = TRUE, description = 'Client' WHERE id = 3 AND (description = 'Clients' OR description = '');
UPDATE groups SET is_system = TRUE WHERE id IN (1, 2, 3);
SELECT setval(pg_get_serial_sequence('groups', 'id'), COALESCE((SELECT MAX(id) FROM groups), 3));

-- Role inheritance support
ALTER TABLE groups ADD COLUMN IF NOT EXISTS inherits_from INT REFERENCES groups(id) ON DELETE SET NULL;

-- Permission audit logging
CREATE TABLE IF NOT EXISTS permission_audit_log (
    id SERIAL PRIMARY KEY,
    actor_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    actor_name VARCHAR(200) NOT NULL,
    action VARCHAR(50) NOT NULL,
    target_type VARCHAR(50) NOT NULL,
    target_id INT NOT NULL,
    old_permissions JSONB NOT NULL DEFAULT '{}'::jsonb,
    new_permissions JSONB NOT NULL DEFAULT '{}'::jsonb,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_permission_audit_log_actor ON permission_audit_log(actor_id);
CREATE INDEX IF NOT EXISTS idx_permission_audit_log_target ON permission_audit_log(target_type, target_id);
CREATE INDEX IF NOT EXISTS idx_permission_audit_log_created ON permission_audit_log(created DESC);

-- Public website contact messages & quote inquiries
CREATE TABLE IF NOT EXISTS contact_messages (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    service TEXT NOT NULL DEFAULT '',
    scopes JSONB NOT NULL DEFAULT '[]'::jsonb,
    location TEXT NOT NULL DEFAULT '',
    budget TEXT NOT NULL DEFAULT '',
    message TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'unread',
    admin_note TEXT NOT NULL DEFAULT '',
    lead_id INT REFERENCES leads(id) ON DELETE SET NULL,
    created TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_contact_messages_status_created ON contact_messages(status, created DESC);

-- Lead BOQ presentation, share links, and pre-client deal workflow
ALTER TABLE invoices ALTER COLUMN to_id DROP NOT NULL;
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS lead_id INT REFERENCES leads(id) ON DELETE SET NULL;
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS share_token TEXT NOT NULL DEFAULT '';
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS lead_note TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_invoices_lead ON invoices(lead_id);
CREATE INDEX IF NOT EXISTS idx_invoices_share_token ON invoices(share_token) WHERE share_token <> '';
