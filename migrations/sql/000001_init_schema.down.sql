-- Drop tables in reverse order of creation (to handle foreign key dependencies)
DROP TABLE IF EXISTS `user_like_item`;
DROP TABLE IF EXISTS `password_recovery`;
DROP TABLE IF EXISTS `blog_tag`;
DROP TABLE IF EXISTS `blog`;
DROP TABLE IF EXISTS `event_item`;
DROP TABLE IF EXISTS `event`;
DROP TABLE IF EXISTS `item_image`;
DROP TABLE IF EXISTS `item_order`;
DROP TABLE IF EXISTS `order`;
DROP TABLE IF EXISTS `cart`;
DROP TABLE IF EXISTS `item`;
DROP TABLE IF EXISTS `user`;
DROP TABLE IF EXISTS `group_item`;
DROP TABLE IF EXISTS `image`;
