CREATE TABLE `urlmap`(

    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT UNSIGNED NOT NULL
    `surl` varchar(10) NOT NULL,
    `lurl` varchar(200)  NOT NULL,
    `md5` char(32)  NOT NULL ,

    `status` tinyint unsigned NOT NULL DEFAULT '0' COMMENT '0:正常 1:失效',
    `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `created_by`  varchar(50) NOT NULL DEFAULT '',

    PRIMARY KEY (`id`),
    INDEX (`status`),
    UNIQUE KEY (`surl`),
    UNIQUE KEY (`md5`)
)ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
