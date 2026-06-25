-- Тестовые данные для Aulstay
-- Запуск:
--   psql -U postgres -d aulstay -f testdata/seed/seed.sql (перед этим скопировать файл в файловую систему докера в папку tmp)
-- либо скопировать содержимое и выполнить в консоли БД.
--
-- id домиков и броней совпадают с переменными Bruno-коллекции (home_id, booking_id),
-- чтобы запросы работали сразу после наполнения базы.

-- Дома
INSERT INTO homes (id, host_name, host_phone, title, description, district, village, price_per_night, max_guests, amenities, photos) VALUES
(
  '11111111-1111-1111-1111-111111111111',
  'Магомед Абдулаев',
  '+79281112233',
  'Горный дом в Гунибе',
  'Просторный каменный дом на краю плато с панорамным видом на горы. Традиционный интерьер, большая терраса для завтраков на свежем воздухе. Рядом — Гунибская крепость и водопад.',
  'Гунибский',
  'Гуниб',
  3500.00,
  6,
  ARRAY['wifi', 'kitchen', 'heating', 'parking', 'terrace'],
  ARRAY['https://storage.yandexcloud.net/aulstay-photos/1.jpg', 'https://storage.yandexcloud.net/aulstay-photos/2.jpg']
),
(
  '22222222-2222-2222-2222-222222222222',
  'Патимат Гасанова',
  '+79284445566',
  'Сакля у Сулакского каньона',
  'Уютная сакля в аварском стиле в 10 минутах от смотровой площадки Сулакского каньона. Во дворе мангал и тандыр. Хозяйка готовит домашний хинкал по запросу.',
  'Казбековский',
  'Дубки',
  5000.00,
  4,
  ARRAY['wifi', 'kitchen', 'heating', 'mangal', 'tandyr'],
  ARRAY['https://storage.yandexcloud.net/aulstay-photos/3.jpg']
),
(
  '33333333-3333-3333-3333-333333333333',
  'Ахмед Курбанов',
  '+79287778899',
  'Дом с садом в Табасаране',
  'Деревянный дом в ореховом саду. Тихое место, чистый воздух, родниковая вода. Идеально для семей с детьми. До ковровой мастерской — 5 минут пешком.',
  'Табасаранский',
  'Хучни',
  2800.00,
  5,
  ARRAY['kitchen', 'heating', 'garden', 'parking'],
  ARRAY['https://storage.yandexcloud.net/aulstay-photos/4.jpg', 'https://storage.yandexcloud.net/aulstay-photos/5.jpg']
);

-- Бронирования
-- Даты подобраны относительно лета 2026: confirmed/pending — в будущем (держат календарь),
-- completed/cancelled — в прошлом.
INSERT INTO bookings (id, home_id, guest_name, guest_phone, guest_email, guest_count, check_in, check_out, total_price, status, comment) VALUES
(
  'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa',
  '11111111-1111-1111-1111-111111111111',
  'Заира Магомедова',
  '+79031112233',
  'zaira@example.com',
  4,
  '2026-06-30',
  '2026-07-04',
  14000.00,  -- 4 ночи × 3500
  'confirmed',
  'Хотим организовать поход к водопаду, подскажите гида'
),
(
  'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb',
  '22222222-2222-2222-2222-222222222222',
  'Артём Волков',
  '+79161234567',
  'artem.volkov@example.com',
  2,
  '2026-07-07',
  '2026-07-10',
  15000.00,  -- 3 ночи × 5000
  'pending',
  'Первый раз в Дагестане, хотим попробовать местную кухню'
),
(
  'cccccccc-cccc-cccc-cccc-cccccccccccc',
  '11111111-1111-1111-1111-111111111111',
  'Мария Иванова',
  '+79251234567',
  'maria.iv@example.com',
  2,
  '2026-06-01',
  '2026-06-04',
  10500.00,  -- 3 ночи × 3500
  'completed',
  NULL
),
(
  'dddddddd-dddd-dddd-dddd-dddddddddddd',
  '33333333-3333-3333-3333-333333333333',
  'Камиль Алиев',
  '+79285554433',
  'kamil@example.com',
  5,
  '2026-06-10',
  '2026-06-15',
  14000.00,  -- 5 ночей × 2800
  'cancelled',
  'Едем большой семьёй'
);