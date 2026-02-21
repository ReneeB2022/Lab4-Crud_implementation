CREATE TABLE IF NOT EXISTS Departments(
    department_id SERIAL PRIMARY KEY,
    department_name text NOT NULL,
    department_code text NOT NULL,
    created_at timestamp(0) WITH TIME ZONE NOT NULL DEFAULT NOW()
);