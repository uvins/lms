-- 1. Создание таблиц (УПРОЩЕННЫЕ РОЛИ)

CREATE TABLE IF NOT EXISTS users (
                                     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                     email VARCHAR(150) NOT NULL UNIQUE,
                                     phone VARCHAR(20) NOT NULL UNIQUE,
                                     hashed_password VARCHAR(255) NOT NULL,
                                     first_name VARCHAR(50),
                                     middle_name VARCHAR(50),
                                     last_name VARCHAR(50),
                                     organisation_name VARCHAR(255),

                                     role VARCHAR(20) NOT NULL DEFAULT 'user', -- 'user', 'admin'

                                     created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                     updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                     deleted_at timestamp with time zone NULL
);

-- Изображения и медиафайлы (без изменений)
CREATE TABLE IF NOT EXISTS images (
                                      id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                      name VARCHAR(150) NOT NULL,
                                      slug VARCHAR(150) NOT NULL UNIQUE,
                                      path_to_file VARCHAR(300) UNIQUE,
                                      url VARCHAR(500),
                                      uploaded_by UUID,
                                      created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                      updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                      deleted_at timestamp with time zone NULL
);

-- Курсы (без изменений)
CREATE TABLE IF NOT EXISTS courses (
                                    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                    name VARCHAR(255) NOT NULL,
                                    short_description VARCHAR(255) NOT NULL,
                                    full_description TEXT NOT NULL,
                                    organisation_name VARCHAR(255) NOT NULL,
                                    logo_image_id UUID,
                                    author_id UUID NOT NULL,
                                    is_published BOOLEAN NOT NULL DEFAULT FALSE,
                                    created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                    published_at timestamp with time zone NULL,
                                    updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                    deleted_at timestamp with time zone NULL
);

CREATE TABLE IF NOT EXISTS questions (
                                         id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                         user_id UUID NOT NULL,
                                         course_id UUID NOT NULL,
                                         block_id UUID NULL,
                                         part_id UUID NULL,
                                         text TEXT NOT NULL,
                                         created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                         updated_at timestamp with time zone NOT NULL DEFAULT NOW()
);

-- Блоки курсов (без изменений)
CREATE TABLE IF NOT EXISTS blocks (
                                      id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                      name VARCHAR(150) NOT NULL,
                                      description VARCHAR(255) NOT NULL,
                                      course_id UUID NOT NULL,
                                      is_published BOOLEAN NOT NULL DEFAULT FALSE,
                                      created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                      published_at timestamp with time zone NULL,
                                      updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                      deleted_at timestamp with time zone NULL
);

-- Части блоков (без изменений)
CREATE TABLE IF NOT EXISTS parts (
                                     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                     name VARCHAR(150) NOT NULL,
                                     description VARCHAR(255) NOT NULL,
                                     block_id UUID NOT NULL,
                                     is_published BOOLEAN NOT NULL DEFAULT FALSE,
                                     published_at timestamp with time zone NULL,
                                     created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                     updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                     deleted_at timestamp with time zone NULL
);

-- Тестовые части (без изменений)
CREATE TABLE IF NOT EXISTS test_parts (
                                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                          name VARCHAR(150) NOT NULL,
                                          question TEXT NOT NULL,
                                          desc_markdown TEXT NOT NULL,
                                          part_id UUID NOT NULL,
                                          is_published BOOLEAN NOT NULL DEFAULT FALSE,
                                          published_at timestamp with time zone NULL,
                                          created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                          updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                          deleted_at timestamp with time zone NULL
);

-- Текстовые части (без изменений)
CREATE TABLE IF NOT EXISTS text_parts (
                                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                          name VARCHAR(150) NOT NULL,
                                          markdown TEXT NOT NULL,
                                          part_id UUID NOT NULL,
                                          is_published BOOLEAN NOT NULL DEFAULT FALSE,
                                          published_at timestamp with time zone NULL,
                                          created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                          updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                          deleted_at timestamp with time zone NULL
);

-- Ответы на тесты (без изменений)
CREATE TABLE IF NOT EXISTS answers (
                                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                       name VARCHAR(150) NULL,
                                       is_correct BOOLEAN NOT NULL DEFAULT FALSE,
                                       test_id UUID NOT NULL,
                                       image_id UUID NULL,
                                       created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                       updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                       deleted_at timestamp with time zone NULL
);

-- Разрешения на доступ к курсам (упрощенная версия)
CREATE TABLE IF NOT EXISTS course_permissions (
                                                  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                                  user_id UUID NOT NULL,
                                                  course_id UUID NOT NULL,
                                                  permission_type VARCHAR(20) NOT NULL DEFAULT 'reader', -- 'reader', 'writer'
                                                  created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                                  updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                                  deleted_at timestamp with time zone NULL,
                                                  UNIQUE(user_id, course_id)
);

-- Дедлайны для блоков (без изменений)
CREATE TABLE IF NOT EXISTS deadlines (
                                         id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                         user_id UUID NOT NULL,
                                         course_id UUID NOT NULL,
                                         block_id UUID NOT NULL,
                                         deadline_time timestamp with time zone NOT NULL,
                                         created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                         updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                         deleted_at timestamp with time zone NULL
);

-- Пройденные блоки (без изменений)
CREATE TABLE IF NOT EXISTS passed_blocks (
                                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                             user_id UUID NOT NULL,
                                             block_id UUID NOT NULL,
                                             created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                             updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                             deleted_at timestamp with time zone NULL,
                                             UNIQUE(user_id, block_id)
);

-- Пройденные текстовые части (без изменений)
CREATE TABLE IF NOT EXISTS passed_text_parts (
                                                 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                                 user_id UUID NOT NULL,
                                                 part_id UUID NOT NULL,
                                                 created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                                 updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                                 deleted_at timestamp with time zone NULL,
                                                 UNIQUE(user_id, part_id)
);

-- Пройденные тестовые части (без изменений)
CREATE TABLE IF NOT EXISTS passed_test_parts (
                                                 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                                 user_id UUID NOT NULL,
                                                 part_id UUID NOT NULL,
                                                 correct_answers INTEGER NOT NULL,
                                                 created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                                 updated_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                                 deleted_at timestamp with time zone NULL,
                                                 UNIQUE(user_id, part_id)
);

-- Refresh токены (без изменений)
CREATE TABLE IF NOT EXISTS refresh_tokens (
                                              id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                              user_id UUID NOT NULL,
                                              token_hash VARCHAR(255) NOT NULL UNIQUE,
                                              expires_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                              created_at timestamp with time zone NOT NULL DEFAULT NOW(),
                                              revoked_at timestamp with time zone NULL
);

-- 2. ВНЕШНИЕ КЛЮЧИ (убраны ссылки на удаленные таблицы)

-- Разрешения → Пользователи и Курсы
ALTER TABLE course_permissions
    ADD CONSTRAINT course_permissions_fk_user
        FOREIGN KEY (user_id) REFERENCES users(id)
            ON DELETE CASCADE;

ALTER TABLE course_permissions
    ADD CONSTRAINT course_permissions_fk_course
        FOREIGN KEY (course_id) REFERENCES courses(id)
            ON DELETE CASCADE;

-- Дедлайны → Пользователи, Курсы, Блоки
ALTER TABLE deadlines
    ADD CONSTRAINT deadlines_fk_user
        FOREIGN KEY (user_id) REFERENCES users(id)
            ON DELETE CASCADE;

ALTER TABLE deadlines
    ADD CONSTRAINT deadlines_fk_course
        FOREIGN KEY (course_id) REFERENCES courses(id)
            ON DELETE CASCADE;

ALTER TABLE deadlines
    ADD CONSTRAINT deadlines_fk_block
        FOREIGN KEY (block_id) REFERENCES blocks(id)
            ON DELETE CASCADE;

-- Блоки → Курсы
ALTER TABLE blocks
    ADD CONSTRAINT blocks_fk_course
        FOREIGN KEY (course_id) REFERENCES courses(id)
            ON DELETE CASCADE;

-- Части → Блоки
ALTER TABLE parts
    ADD CONSTRAINT parts_fk_block
        FOREIGN KEY (block_id) REFERENCES blocks(id)
            ON DELETE CASCADE;

-- Тестовые части → Части
ALTER TABLE test_parts
    ADD CONSTRAINT test_parts_fk_part
        FOREIGN KEY (part_id) REFERENCES parts(id)
            ON DELETE CASCADE;

-- Текстовые части → Части
ALTER TABLE text_parts
    ADD CONSTRAINT text_parts_fk_part
        FOREIGN KEY (part_id) REFERENCES parts(id)
            ON DELETE CASCADE;

-- Ответы → Тестовые части
ALTER TABLE answers
    ADD CONSTRAINT answers_fk_test
        FOREIGN KEY (test_id) REFERENCES test_parts(id)
            ON DELETE CASCADE;

-- Пройденные блоки → Пользователи и Блоки
ALTER TABLE passed_blocks
    ADD CONSTRAINT passed_blocks_fk_user
        FOREIGN KEY (user_id) REFERENCES users(id)
            ON DELETE CASCADE;

ALTER TABLE passed_blocks
    ADD CONSTRAINT passed_blocks_fk_block
        FOREIGN KEY (block_id) REFERENCES blocks(id)
            ON DELETE CASCADE;

-- Пройденные текстовые части → Пользователи и Части
ALTER TABLE passed_text_parts
    ADD CONSTRAINT passed_text_parts_fk_user
        FOREIGN KEY (user_id) REFERENCES users(id)
            ON DELETE CASCADE;

ALTER TABLE passed_text_parts
    ADD CONSTRAINT passed_text_parts_fk_part
        FOREIGN KEY (part_id) REFERENCES parts(id)
            ON DELETE CASCADE;

-- Пройденные тестовые части → Пользователи и Части
ALTER TABLE passed_test_parts
    ADD CONSTRAINT passed_test_parts_fk_user
        FOREIGN KEY (user_id) REFERENCES users(id)
            ON DELETE CASCADE;

ALTER TABLE passed_test_parts
    ADD CONSTRAINT passed_test_parts_fk_part
        FOREIGN KEY (part_id) REFERENCES parts(id)
            ON DELETE CASCADE;

-- Вопросы → Пользователи, Курсы, Блоки, Части
ALTER TABLE questions
    ADD CONSTRAINT questions_fk_user
        FOREIGN KEY (user_id) REFERENCES users(id)
            ON DELETE CASCADE;

ALTER TABLE questions
    ADD CONSTRAINT questions_fk_course
        FOREIGN KEY (course_id) REFERENCES courses(id)
            ON DELETE CASCADE;

ALTER TABLE questions
    ADD CONSTRAINT questions_fk_block
        FOREIGN KEY (block_id) REFERENCES blocks(id)
            ON DELETE CASCADE;

ALTER TABLE questions
    ADD CONSTRAINT questions_fk_part
        FOREIGN KEY (part_id) REFERENCES parts(id)
            ON DELETE CASCADE;

-- Refresh токены → Пользователи
ALTER TABLE refresh_tokens
    ADD CONSTRAINT refresh_tokens_fk_user
        FOREIGN KEY (user_id) REFERENCES users(id)
            ON DELETE CASCADE;

-- 3. ЦИКЛИЧЕСКИЕ ЗАВИСИМОСТИ (без изменений)

-- Изображения → Пользователи (кто загрузил) и Курсы
ALTER TABLE images
    ADD CONSTRAINT images_fk_uploaded_by
        FOREIGN KEY (uploaded_by) REFERENCES users(id)
            ON DELETE SET NULL;

-- Курсы → Пользователи (автор) и Изображения (логотип)
ALTER TABLE courses
    ADD CONSTRAINT courses_fk_author
        FOREIGN KEY (author_id) REFERENCES users(id)
            ON DELETE RESTRICT;

ALTER TABLE courses
    ADD CONSTRAINT courses_fk_logo_image
        FOREIGN KEY (logo_image_id) REFERENCES images(id)
            ON DELETE SET NULL;

-- Ответы → Изображения
ALTER TABLE answers
    ADD CONSTRAINT answers_fk_image
        FOREIGN KEY (image_id) REFERENCES images(id)
            ON DELETE SET NULL;

-- 4. ФУНКЦИЯ ДЛЯ ОБНОВЛЕНИЯ updated_at (без изменений)
CREATE OR REPLACE FUNCTION update_updated_at_column()
    RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 5. ТРИГГЕРЫ ДЛЯ ВСЕХ ТАБЛИЦ (обновлен список таблиц)
DO $$
    DECLARE
        tbl_name text;
    BEGIN
        FOR tbl_name IN
            SELECT table_name FROM information_schema.tables
            WHERE table_schema = 'public'
              AND table_type = 'BASE TABLE'
              AND table_name IN (
                                 'users', 'images', 'courses', 'blocks', 'parts',
                                 'test_parts', 'text_parts', 'answers',
                                 'course_permissions', 'deadlines', 'passed_blocks',
                                 'passed_text_parts', 'passed_test_parts', 'questions',
                                 'refresh_tokens'
                )
            LOOP
                EXECUTE format('
            DROP TRIGGER IF EXISTS trigger_update_updated_at ON %s;
            CREATE TRIGGER trigger_update_updated_at
            BEFORE UPDATE ON %s
            FOR EACH ROW
            EXECUTE FUNCTION update_updated_at_column();
        ', tbl_name, tbl_name);
            END LOOP;
    END $$;

-- 6. ИНДЕКСЫ ДЛЯ ПРОИЗВОДИТЕЛЬНОСТИ (обновлены, убраны индексы для удаленных таблиц)

-- users (добавлены индексы для новой структуры)
CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
CREATE INDEX IF NOT EXISTS idx_users_phone ON users (phone);
CREATE INDEX IF NOT EXISTS idx_users_organisation ON users (organisation_name);
CREATE INDEX IF NOT EXISTS idx_users_name_search ON users (first_name, middle_name, last_name);
CREATE INDEX IF NOT EXISTS idx_users_role ON users (role);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users (created_at);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users (id) WHERE deleted_at IS NULL;

-- images
CREATE INDEX IF NOT EXISTS idx_images_slug ON images (slug);
CREATE INDEX IF NOT EXISTS idx_images_uploaded_by ON images (uploaded_by);
CREATE INDEX IF NOT EXISTS idx_images_created_at ON images (created_at);

-- courses
CREATE INDEX IF NOT EXISTS idx_courses_name ON courses (name);
CREATE INDEX IF NOT EXISTS idx_courses_organisation ON courses (organisation_name);
CREATE INDEX IF NOT EXISTS idx_courses_author ON courses (author_id);
CREATE INDEX IF NOT EXISTS idx_courses_published ON courses (is_published);
CREATE INDEX IF NOT EXISTS idx_courses_author_published ON courses (author_id, is_published);
CREATE INDEX IF NOT EXISTS idx_courses_published_at ON courses (published_at) WHERE published_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_courses_deleted_at ON courses (id) WHERE deleted_at IS NULL;

-- blocks
CREATE INDEX IF NOT EXISTS idx_blocks_course ON blocks (course_id);
CREATE INDEX IF NOT EXISTS idx_blocks_published ON blocks (is_published);
CREATE INDEX IF NOT EXISTS idx_blocks_course_status ON blocks (course_id, is_published, deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_blocks_published_at ON blocks (published_at) WHERE published_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_blocks_deleted_at ON blocks (id) WHERE deleted_at IS NULL;

-- parts
CREATE INDEX IF NOT EXISTS idx_parts_block ON parts (block_id);
CREATE INDEX IF NOT EXISTS idx_parts_published ON parts (is_published);
CREATE INDEX IF NOT EXISTS idx_parts_block_status ON parts (block_id, is_published, deleted_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_parts_published_at ON parts (published_at) WHERE published_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_parts_deleted_at ON parts (id) WHERE deleted_at IS NULL;

-- test_parts
CREATE INDEX IF NOT EXISTS idx_test_parts_part ON test_parts (part_id);
CREATE INDEX IF NOT EXISTS idx_test_parts_published ON test_parts (is_published);
CREATE INDEX IF NOT EXISTS idx_test_parts_published_at ON test_parts (published_at) WHERE published_at IS NOT NULL;

-- text_parts
CREATE INDEX IF NOT EXISTS idx_text_parts_part ON text_parts (part_id);
CREATE INDEX IF NOT EXISTS idx_text_parts_published ON text_parts (is_published);
CREATE INDEX IF NOT EXISTS idx_text_parts_published_at ON text_parts (published_at) WHERE published_at IS NOT NULL;

-- answers
CREATE INDEX IF NOT EXISTS idx_answers_test ON answers (test_id);
CREATE INDEX IF NOT EXISTS idx_answers_correct ON answers (is_correct) WHERE is_correct = TRUE;
CREATE INDEX IF NOT EXISTS idx_answers_image ON answers (image_id);

-- course_permissions (обновленные индексы)
CREATE INDEX IF NOT EXISTS idx_course_permissions_user ON course_permissions (user_id);
CREATE INDEX IF NOT EXISTS idx_course_permissions_course ON course_permissions (course_id);
CREATE INDEX IF NOT EXISTS idx_course_permissions_user_course ON course_permissions (user_id, course_id);
CREATE INDEX IF NOT EXISTS idx_course_permissions_type ON course_permissions (permission_type);
CREATE INDEX IF NOT EXISTS idx_course_permissions_user_type ON course_permissions (user_id, permission_type);

-- deadlines
CREATE INDEX IF NOT EXISTS idx_deadlines_user ON deadlines (user_id);
CREATE INDEX IF NOT EXISTS idx_deadlines_course ON deadlines (course_id);
CREATE INDEX IF NOT EXISTS idx_deadlines_block ON deadlines (block_id);
CREATE INDEX IF NOT EXISTS idx_deadlines_time ON deadlines (deadline_time);
CREATE INDEX IF NOT EXISTS idx_deadlines_user_course ON deadlines (user_id, course_id);

-- passed_blocks
CREATE INDEX IF NOT EXISTS idx_passed_blocks_user ON passed_blocks (user_id);
CREATE INDEX IF NOT EXISTS idx_passed_blocks_block ON passed_blocks (block_id);

-- passed_text_parts
CREATE INDEX IF NOT EXISTS idx_passed_text_parts_user ON passed_text_parts (user_id);
CREATE INDEX IF NOT EXISTS idx_passed_text_parts_part ON passed_text_parts (part_id);

-- passed_test_parts
CREATE INDEX IF NOT EXISTS idx_passed_test_parts_user ON passed_test_parts (user_id);
CREATE INDEX IF NOT EXISTS idx_passed_test_parts_part ON passed_test_parts (part_id);

-- questions
CREATE INDEX IF NOT EXISTS idx_questions_user ON questions (user_id);
CREATE INDEX IF NOT EXISTS idx_questions_course ON questions (course_id);
CREATE INDEX IF NOT EXISTS idx_questions_block ON questions (block_id);
CREATE INDEX IF NOT EXISTS idx_questions_part ON questions (part_id);
CREATE INDEX IF NOT EXISTS idx_questions_created_at ON questions (created_at);

-- refresh_tokens
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user ON refresh_tokens (user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires ON refresh_tokens (expires_at);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_revoked ON refresh_tokens (revoked_at) WHERE revoked_at IS NULL;

-- Составные индексы для иерархических запросов
CREATE INDEX IF NOT EXISTS idx_blocks_course_published ON blocks (course_id, is_published, published_at);
CREATE INDEX IF NOT EXISTS idx_parts_block_published ON parts (block_id, is_published, published_at);

-- Индексы для фильтрации опубликованного контента
CREATE INDEX IF NOT EXISTS idx_courses_published_filter ON courses (id) WHERE is_published = TRUE AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_blocks_published_filter ON blocks (id, course_id) WHERE is_published = TRUE AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_parts_published_filter ON parts (id, block_id) WHERE is_published = TRUE AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_test_parts_published_filter ON test_parts (id, part_id) WHERE is_published = TRUE AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_text_parts_published_filter ON text_parts (id, part_id) WHERE is_published = TRUE AND deleted_at IS NULL;

-- 7. КОММЕНТАРИИ К СТРУКТУРЕ (обновлены)
COMMENT ON TABLE users IS 'Пользователи системы обучения';
COMMENT ON COLUMN users.role IS 'Роль пользователя: student, teacher, admin';

COMMENT ON TABLE images IS 'Медиафайлы системы';
COMMENT ON COLUMN images.uploaded_by IS 'Пользователь, загрузивший файл (SET NULL при удалении)';

COMMENT ON TABLE courses IS 'Учебные курсы';
COMMENT ON COLUMN courses.logo_image_id IS 'Логотип курса (может быть NULL)';
COMMENT ON COLUMN courses.author_id IS 'Автор курса (RESTRICT при удалении)';

COMMENT ON TABLE blocks IS 'Блоки курсов (главы, модули)';
COMMENT ON TABLE parts IS 'Части блоков (уроки)';

COMMENT ON TABLE test_parts IS 'Тестовые задания';
COMMENT ON TABLE text_parts IS 'Текстовые материалы';

COMMENT ON TABLE answers IS 'Варианты ответов для тестов';
COMMENT ON COLUMN answers.image_id IS 'Изображение для варианта ответа (опционально)';

COMMENT ON TABLE course_permissions IS 'Разрешения пользователей на доступ к курсам';
COMMENT ON COLUMN course_permissions.permission_type IS 'Тип доступа: view, edit, owner';

COMMENT ON TABLE questions IS 'Вопросы пользователей по контенту';
COMMENT ON TABLE refresh_tokens IS 'Токены обновления для аутентификации';

COMMENT ON TABLE deadlines IS 'Дедлайны для блоков курсов';
COMMENT ON TABLE passed_blocks IS 'Пройденные пользователями блоки';
COMMENT ON TABLE passed_text_parts IS 'Пройденные текстовые части';
COMMENT ON TABLE passed_test_parts IS 'Пройденные тестовые части';