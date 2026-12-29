
CREATE DATABASE inventory_db;
CREATE DATABASE notification_db;

\connect order_db
\i /schemas/order-schema.sql

\connect inventory_db
\i /schemas/inventory-schema.sql

\connect notification_db
\i /schemas/notification-schema.sql