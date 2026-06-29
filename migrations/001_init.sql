-- +goose Up
create table homes (
  id uuid primary key default gen_random_uuid(),
  host_name varchar(255) not null, -- имя хозяина
  host_phone varchar(20) not null, -- телефон хозяина
  title varchar(255) not null,
  description text,
  district varchar(100) not null, -- район Дагестана
  village varchar(100) not null, -- село
  price_per_night decimal (6, 2) not null,
  max_guests smallint not null check (max_guests > 0),
  amenities text[], -- ["wifi", "kitchen", "heating"]
  photos text[],
  is_active boolean default true,
  created_at timestamp default now(),
  updated_at timestamp
);

create table bookings (
  id uuid primary key default gen_random_uuid(),
  home_id uuid not null references homes(id) on delete restrict,
  guest_name varchar(255) not null,
  guest_phone varchar(20) not null,
  guest_email varchar(255) not null,
  guest_count smallint not null check (guest_count > 0),
  check_in date not null, -- дата заезда
  check_out date not null check (check_out > check_in), -- дата выезда
  total_price decimal(10,2) not null, -- nights * price_per_night, снэпшот цены на момент бронирования
  status varchar(20) DEFAULT 'pending', -- pending, confirmed, cancelled, completed, позже нужно добавить индекс
  -- Для ручного процесса
  comment text, -- пожелания гостя
  admin_notes text, -- наши заметки после звонка
  created_at timestamp default now(),
  updated_at timestamp
);

create index idx_bookings_home_id on bookings(home_id);

create table partners (
  id uuid primary key default gen_random_uuid(),
  name varchar(255) not null,
  phone varchar(20) not null,
  email varchar(255),
  status varchar(20) default 'new', -- contacted, approved, rejected
  created_at timestamp default now(),
  updated_at timestamp
);