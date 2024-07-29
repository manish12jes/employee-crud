ALTER TABLE `customer_addresses`
DROP `longitude`,
DROP `latitude`,
DROP `address_number`,
DROP `address_note`;

ALTER TABLE `sales_order_shippings`
DROP `shipping_note`;

DROP TABLE `hyper_survey_lists`;
DROP TABLE `hyper_survey_answers`;
DROP TABLE `hyper_glossaries`;

ALTER TABLE `stores`
DROP `longitude`,
DROP `latitude`
;

DROP TABLE `master_sales_order_item_status`;

DROP TABLE `hyper_category_configs`;
DROP TABLE `hyper_delivery_times`;
DROP TABLE `hyper_delivery_time_slots`;
DROP TABLE `hyper_delivery_time_payments`;
DROP TABLE `hyper_store_riders`;
DROP TABLE `hyper_shopping_lists`;
DROP TABLE `hyper_shopping_list_details`;
DROP TABLE `hyper_sales_orders`;
DROP TABLE `hyper_sales_order_item_histories`;
DROP TABLE `hyper_store_banners`;
DROP TABLE `hyper_sales_order_offline_items`;
