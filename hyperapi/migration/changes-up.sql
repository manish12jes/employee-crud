ALTER TABLE `customer_addresses`
    ADD COLUMN `longitude` FLOAT(10,6) NULL COMMENT 'hyper field',
    ADD COLUMN `latitude` FLOAT(10,6) NULL COMMENT 'hyper field',
    ADD COLUMN `address_number` VARCHAR(45) COMMENT 'hyper field',
    ADD COLUMN `address_note` TEXT COMMENT 'hyper field';

 ALTER TABLE `sales_order_shippings`
    ADD COLUMN `shipping_note` TEXT NULL COMMENT 'hyper field' ;


DROP TABLE IF EXISTS `hyper_glossaries`;
CREATE TABLE `hyper_glossaries` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `keyword` varchar(100) NOT NULL,
  `en_word` text,
  `id_word` text,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;

INSERT INTO `hyper_glossaries` (`id`, `keyword`, `en_word`, `id_word`) VALUES
(1, 'birthday_text',    'Birthday', 'Lahir'),
(2, 'choose_language_text', 'Choose Language',  'Pilih Bahasa'),
(3, 'choose_store_text',    'Choose Store', 'Pilih Toko'),
(4, 'confirm_text', 'Confirm',  'Konfirmasi'),
(5, 'continue_text',    'Continue', 'Lanjutkan'),
(6, 'female_text',  'Female',   'Wanita'),
(7, 'i_am_text',    'I am', 'Saya'),
(8, 'location_history_text',    'Location History', 'Riwayat Lokasi'),
(9, 'male_text',    'Male', 'Pria'),
(10,    'name_text',    'Name', 'Nama'),
(11,    'or_text',  'OR',   'ATAU'),
(12,    'password_confirmation_text',   'Password Confirmation',    'Konfirmasi Password'),
(13,    'send_to_this_location_pin_text',   'SEND TO THIS LOCATION',    'KIRIM KE SINI'),
(14,    'send_to_this_location_text',   'SEND TO',  'KIRIM KE'),
(17,    'sign_in_text', 'Sign In',  'Masuk'),
(18,    'sign_up_text', 'Sign Up',  'Daftar'),
(19,    'sign_up_with_facebook_text',   'Sign Up with Facebook',    'Daftar dengan Facebook'),
(20,    'sign_up_with_google_text', 'Sign Up with Google',  'Daftar dengan Google'),
(21,    'skip_text',    'SKIP', 'LEWATKAN'),
(22,    'socmed_friend_relatives_ads_text', 'Social Media, Friends and Family, Ads',    'Media Sosial, Teman dan Keluarga, Iklan'),
(23,    'tagline_text', 'For Your Daily Needs', 'Untuk Kebutuhan Harian Anda'),
(24,    'tell_more_about_you_text', 'Tell more about you',  'Mohon beri tahu lebih banyak tentang diri Anda.'),
(25,    'welcome_text', 'Welcome!', 'Selamat Datang!'),
(26,    'where_do_you_hear_us_from_text',   'Where do you hear us?',    'Dari mana Anda tahu HYPER?'),
(27,    'santik_luar_biasa',    'santik Georgeous', 'santik Asem'),
(52,    'test_key', 'key',  'kunci');

DROP TABLE IF EXISTS `hyper_survey_answers`;
CREATE TABLE `hyper_survey_answers` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `id_hyper_survey_list` int(11) NOT NULL,
  `customer_id` int(11) NOT NULL,
  PRIMARY KEY (`id`),
  KEY `hyper_survey_answers_ibfk_1` (`id_hyper_survey_list`),
  CONSTRAINT `hyper_survey_answers_ibfk_1` FOREIGN KEY (`id_hyper_survey_list`) REFERENCES `hyper_survey_lists` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;


DROP TABLE IF EXISTS `hyper_survey_lists`;
CREATE TABLE `hyper_survey_lists` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `text_id` text NOT NULL,
  `text_en` text NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;

INSERT INTO `hyper_survey_lists` (`id`, `text_id`, `text_en`) VALUES
(1, 'Media Sosial', 'Social Media'),
(2, 'Teman dan Keluarga',   'Friends and Family'),
(3, 'Iklan',    'Ads');


ALTER TABLE `stores`
    ADD COLUMN `longitude` FLOAT(10,6) NULL COMMENT 'hyper field',
    ADD COLUMN `latitude` FLOAT(10,6) NULL COMMENT 'hyper field',
    ADD COLUMN `fg_delivery` TINYINT(1) NOT NULL DEFAULT 1 COMMENT 'hyper field';

CREATE TABLE IF NOT EXISTS `hyper_category_configs` (
    `id` INT NOT NULL AUTO_INCREMENT,
    `fg_state` TINYINT(1) NULL DEFAULT 0 COMMENT 'the default is 0 which means the category is inactive. So, select just inactive config of category to compare with the master of categories.',
    `category_id` INT NOT NULL,
    `store_id` INT NOT NULL,
    PRIMARY KEY (`id`),
    INDEX `fk_category_configs_categories1_idx` (`category_id` ASC),
    INDEX `fk_category_configs_stores1_idx` (`store_id` ASC),
    CONSTRAINT `fk_category_categories1`
        FOREIGN KEY (`category_id`)
        REFERENCES `categories` (`id`)
        ON DELETE NO ACTION ON UPDATE NO ACTION,
    CONSTRAINT `fk_category_stores1`
        FOREIGN KEY (`store_id`)
        REFERENCES `stores` (`id`)
        ON DELETE NO ACTION ON UPDATE NO ACTION)
ENGINE=InnoDB DEFAULT CHARSET=utf8;

DROP TABLE IF EXISTS `hyper_delivery_times`;
CREATE TABLE `hyper_delivery_times` (
  `id` int(11) unsigned NOT NULL AUTO_INCREMENT,
  `caption` varchar(255) DEFAULT NULL,
  `start_time` time DEFAULT NULL,
  `end_time` time DEFAULT NULL,
  `fg_status` int(11) NOT NULL DEFAULT '1' COMMENT '0: Inactive, 1: Active',
  `max_order_hour_before` decimal(5,1) NULL,
  `created_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `created_by` varchar(255) NOT NULL DEFAULT '',
  `modified_time` datetime DEFAULT NULL,
  `modified_by` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;


DROP TABLE IF EXISTS `hyper_delivery_time_payments`;
CREATE TABLE `hyper_delivery_time_payments` (
  `id` int(11) unsigned NOT NULL AUTO_INCREMENT,
  `hyper_delivery_time_id` int(11) NOT NULL,
  `payment_method_id` int(11) NOT NULL,
  `max_paid_before_hour` decimal(5,1) NOT NULL,
  PRIMARY KEY (`id`),
  KEY `payment_method_id` (`payment_method_id`),
  CONSTRAINT `hyper_delivery_time_payments_ibfk_1` FOREIGN KEY (`payment_method_id`) REFERENCES `payment_methods` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=latin1;


DROP TABLE IF EXISTS `hyper_delivery_time_slots`;
CREATE TABLE `hyper_delivery_time_slots` (
  `id` int(11) unsigned NOT NULL AUTO_INCREMENT,
  `hyper_delivery_time_id` int(11) NOT NULL,
  `dayofweek` int(1) DEFAULT NULL COMMENT '1: Monday, ..., 7: Sunday',
  `order_capacity` int(5) DEFAULT NULL,
  `created_time` datetime DEFAULT NULL,
  `modified_time` datetime DEFAULT NULL,
  `store_id` int(11) DEFAULT NULL,
  `price` decimal(25,2) NOT NULL DEFAULT '0.00',
  `fg_active` int(1) NOT NULL DEFAULT '1' COMMENT '0: Inactive, 1: Active',
  PRIMARY KEY (`id`),
  KEY `store_id` (`store_id`)
) ENGINE=InnoDB DEFAULT CHARSET=latin1;

CREATE TABLE IF NOT EXISTS `hyper_store_riders` (
    `id` INT NOT NULL AUTO_INCREMENT,
    `rider` VARCHAR(45) NOT NULL,
    `store_id` INT NOT NULL,
    `created_time` DATETIME NOT NULL DEFAULT NOW(),
    `modified_time` DATETIME NULL ON UPDATE CURRENT_TIMESTAMP,
    `modified_by` INT NULL,
    PRIMARY KEY (`id`) ,
    INDEX `fk_store_riders_stores1_idx` (`store_id` ASC) ,
    CONSTRAINT `fk_store_riders_stores1`
        FOREIGN KEY (`store_id`)
        REFERENCES `stores` (`id`)
        ON DELETE NO ACTION ON UPDATE NO ACTION)
ENGINE = InnoDB DEFAULT CHARSET=utf8;

CREATE TABLE IF NOT EXISTS `hyper_shopping_lists` (
    `id` INT NOT NULL AUTO_INCREMENT,
    `caption` VARCHAR(255) NOT NULL,
    `hyper_store_id` INT NOT NULL,
    `customer_id` INT NOT NULL,
    `created_time` DATETIME NOT NULL DEFAULT NOW(),
    `modified_time` DATETIME ON UPDATE CURRENT_TIMESTAMP,
    `is_default` tinyint(4) NOT NULL DEFAULT '0',
    PRIMARY KEY (`id`) ,
    INDEX `fk_shopping_lists_stores1_idx` (`hyper_store_id` ASC) ,
    CONSTRAINT `fk_shopping_lists_stores1`
        FOREIGN KEY (`hyper_store_id`)
        REFERENCES `stores` (`id`)
        ON DELETE NO ACTION ON UPDATE NO ACTION,
    CONSTRAINT `fk_shopping_lists_customers1`
        FOREIGN KEY (`customer_id`)
        REFERENCES `customers` (`id`)
        ON DELETE NO ACTION ON UPDATE NO ACTION)
ENGINE = InnoDB DEFAULT CHARSET=utf8;

ALTER TABLE `hyper_shopping_lists`
ADD UNIQUE `hyper_store_id_customer_id_caption_is_default` (`hyper_store_id`, `customer_id`, `caption`, `is_default`);

CREATE TABLE IF NOT EXISTS `hyper_shopping_list_details` (
    `id` INT NOT NULL AUTO_INCREMENT,
    `hyper_shopping_list_id` INT NOT NULL,
    `product_variant_id` INT NULL,
    PRIMARY KEY (`id`),
    CONSTRAINT `fk_shopping_list_shopping_lists1`
        FOREIGN KEY (`hyper_shopping_list_id`)
        REFERENCES `hyper_shopping_lists` (`id`)
        ON DELETE NO ACTION ON UPDATE NO ACTION,
    CONSTRAINT `fk_shopping_list_product_variants1`
        FOREIGN KEY (`product_variant_id`)
        REFERENCES `product_variants` (`id`)
        ON DELETE NO ACTION ON UPDATE NO ACTION)
ENGINE = InnoDB DEFAULT CHARSET=utf8;

ALTER TABLE `hyper_shopping_list_details`
ADD UNIQUE `hyper_shopping_list_id_product_variant_id` (`hyper_shopping_list_id`, `product_variant_id`);

CREATE TABLE IF NOT EXISTS `hyper_sales_orders` (
    `id` INT NOT NULL AUTO_INCREMENT,
    `sales_order_id` INT NULL,
    `finalprice` DECIMAL(52,2),
    `realprice` DECIMAL(52,2) COMMENT 'the real bill price',
    `hyper_delivery_time_slot_id` INT(11) NOT NULL,
    PRIMARY KEY (`id`),
    CONSTRAINT `fk_hyper_sales_orders_sales_orders1`
        FOREIGN KEY (`sales_order_id`)
        REFERENCES `sales_orders` (`id`)
        ON DELETE NO ACTION ON UPDATE NO ACTION)
ENGINE = InnoDB DEFAULT CHARSET=utf8;

ALTER TABLE `hyper_sales_orders`
ADD `hyper_delivery_slot_start` datetime NULL AFTER `hyper_delivery_time_slot_id`,
ADD `hyper_delivery_slot_end` datetime NULL AFTER `hyper_delivery_slot_start`;

CREATE TABLE IF NOT EXISTS `master_sales_order_item_status` (
    `id` INT NOT NULL AUTO_INCREMENT,
    `status` VARCHAR(45) NULL COMMENT 'for hyper only',
    PRIMARY KEY (`id`))
ENGINE = InnoDB DEFAULT CHARSET=utf8;

ALTER TABLE `sales_order_items`
    ADD COLUMN `fg_state` TINYINT(1) COMMENT 'hyper field',
    ADD COLUMN `replacement_for_item_id` INT COMMENT 'hyper field',
    ADD COLUMN `master_sales_order_item_status_id` INT COMMENT 'hyper field',
    ADD CONSTRAINT FOREIGN KEY(`master_sales_order_item_status_id`) REFERENCES `master_sales_order_item_status` (`id`)
        ON DELETE NO ACTION ON UPDATE NO ACTION;

CREATE TABLE IF NOT EXISTS `hyper_sales_order_item_histories` (
    `id` INT NOT NULL AUTO_INCREMENT,
    `sales_order_id` INT,
    `sales_order_item_id` INT NOT NULL,
    `updated_by` VARCHAR(200),
    `created_time` DATETIME DEFAULT NOW(),
    PRIMARY KEY (`id`),
    INDEX `fk_sales_order_item_histories_sales_order_items_1_idx` (`sales_order_item_id` ASC) ,
    CONSTRAINT `fk_sales_order_item_histories_sales_order_items1`
        FOREIGN KEY (`sales_order_item_id`)
        REFERENCES `sales_order_items` (`id`)
        ON DELETE NO ACTION
        ON UPDATE NO ACTION)
ENGINE = InnoDB DEFAULT CHARSET=utf8;

CREATE TABLE IF NOT EXISTS `hyper_store_banners` (
    `id` INT NOT NULL AUTO_INCREMENT,
    `store_id` INT(11),
    `caption` VARCHAR(255),
    `big_photo` VARCHAR(255) COMMENT 'big banner image URL',
    `medium_photo` VARCHAR(255) COMMENT 'medium banner image URL',
    `small_photo` VARCHAR(255) COMMENT 'banner image URL',
    `data` LONGTEXT COMMENT 'list of Variant IDs in JSON format, eg: [1212,45123,98432]',
    `created_time` DATETIME NOT NULL DEFAULT NOW(),
    `created_by` VARCHAR(255),
    `modified_time` DATETIME DEFAULT NULL,
    `modified_by` VARCHAR(255) DEFAULT NULL,
    `start_time` DATETIME DEFAULT NULL,
    `end_time` DATETIME DEFAULT NULL,
    `type` VARCHAR(255) DEFAULT NULL,
    `fg_active` INT(11) DEFAULT '1' COMMENT '1: Active, 0: Removed',
    PRIMARY KEY (`id`),
    CONSTRAINT `fk_store_banners_stores1`
        FOREIGN KEY (`store_id`)
        REFERENCES `stores` (`id`)
        ON DELETE NO ACTION ON UPDATE NO ACTION)
ENGINE = InnoDB DEFAULT CHARSET=utf8;

CREATE TABLE IF NOT EXISTS `hyper_static_images` (
    `id` INT NOT NULL AUTO_INCREMENT,
    `small_image` VARCHAR(255) COMMENT 'small image URL',
    `medium_image` VARCHAR(255) COMMENT 'medium image URL',
    `high_image` VARCHAR(255) COMMENT 'high image URL',
    `keyword` VARCHAR(100) COMMENT 'keyword to determine the image usage',
    `created_time` DATETIME NOT NULL DEFAULT NOW(),
    `created_by` VARCHAR(255),
    PRIMARY KEY (`id`))
ENGINE = InnoDB DEFAULT CHARSET=utf8;

CREATE TABLE `hyper_sales_order_offline_items` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `sales_order_id` int(11) NOT NULL,
  `name` varchar(255) COLLATE utf8_unicode_ci NOT NULL,
  `qty` int(11) NOT NULL,
  `price` decimal(25,2) NOT NULL,
  `replacement_for_item_id` int(11) NOT NULL,
  PRIMARY KEY (`id`),
  KEY `sales_order_id` (`sales_order_id`),
  KEY `replacement_for_item_id` (`replacement_for_item_id`),
  CONSTRAINT `hyper_sales_order_offline_items_ibfk_1` FOREIGN KEY (`sales_order_id`) REFERENCES `sales_orders` (`id`),
  CONSTRAINT `hyper_sales_order_offline_items_ibfk_2` FOREIGN KEY (`replacement_for_item_id`) REFERENCES `sales_order_items` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8 COLLATE=utf8_unicode_ci;