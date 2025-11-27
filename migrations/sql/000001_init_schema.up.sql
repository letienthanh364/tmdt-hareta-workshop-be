-- Image table (no foreign key dependencies)
CREATE TABLE IF NOT EXISTS `image` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    url VARCHAR(200) NOT NULL,
    file_name VARCHAR(200),
    width INT,
    height INT,
    cloud_name VARCHAR(100),
    extension VARCHAR(100)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Group item table (no foreign key dependencies)
CREATE TABLE IF NOT EXISTS `group_item` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    name VARCHAR(100)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- User table (depends on image)
CREATE TABLE IF NOT EXISTS `user` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    name VARCHAR(100),
    email VARCHAR(100),
    password VARCHAR(100),
    salt VARCHAR(100),
    role VARCHAR(50),
    phone VARCHAR(30),
    avatar_id BIGINT,
    FOREIGN KEY (avatar_id) REFERENCES `image`(id) ON DELETE SET NULL,
    INDEX idx_user_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Item table (depends on group_item, image)
CREATE TABLE IF NOT EXISTS `item` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    name VARCHAR(255),
    product_line VARCHAR(255),
    category VARCHAR(255),
    quantity BIGINT,
    discount BIGINT,
    collection VARCHAR(255),
    type VARCHAR(255),
    price BIGINT,
    original_price BIGINT,
    color VARCHAR(255),
    sold BIGINT DEFAULT 0,
    like_count BIGINT DEFAULT 0,
    tag INT DEFAULT 0,
    cron_status INT DEFAULT 0,
    group_id BIGINT,
    description TEXT,
    avatar_id BIGINT,
    `default` TINYINT(1) DEFAULT 0,
    FOREIGN KEY (group_id) REFERENCES `group_item`(id) ON DELETE SET NULL,
    FOREIGN KEY (avatar_id) REFERENCES `image`(id) ON DELETE SET NULL,
    INDEX idx_item_group_id (group_id),
    INDEX idx_item_category (category),
    INDEX idx_item_collection (collection)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Cart table (depends on user, item)
CREATE TABLE IF NOT EXISTS `cart` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    user_id BIGINT,
    item_id BIGINT,
    quantity BIGINT,
    FOREIGN KEY (user_id) REFERENCES `user`(id) ON DELETE CASCADE,
    FOREIGN KEY (item_id) REFERENCES `item`(id) ON DELETE CASCADE,
    INDEX idx_cart_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Order table (depends on user)
CREATE TABLE IF NOT EXISTS `order` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    address VARCHAR(200),
    name VARCHAR(100),
    email VARCHAR(100),
    phone VARCHAR(30),
    user_id BIGINT,
    total BIGINT,
    stripe_session_id VARCHAR(255),
    payment_status INT DEFAULT 0,
    FOREIGN KEY (user_id) REFERENCES `user`(id) ON DELETE SET NULL,
    INDEX idx_order_user_id (user_id),
    INDEX idx_order_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Item order table (depends on item, order)
CREATE TABLE IF NOT EXISTS `item_order` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    item_id BIGINT,
    order_id BIGINT,
    quantity BIGINT,
    FOREIGN KEY (item_id) REFERENCES `item`(id) ON DELETE CASCADE,
    FOREIGN KEY (order_id) REFERENCES `order`(id) ON DELETE CASCADE,
    UNIQUE KEY idx_item_order (item_id, order_id),
    INDEX idx_item_order_item_id (item_id),
    INDEX idx_item_order_order_id (order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Item image table (depends on item, image)
CREATE TABLE IF NOT EXISTS `item_image` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    item_id BIGINT,
    image_id BIGINT,
    color VARCHAR(30),
    FOREIGN KEY (item_id) REFERENCES `item`(id) ON DELETE CASCADE,
    FOREIGN KEY (image_id) REFERENCES `image`(id) ON DELETE CASCADE,
    INDEX idx_item_image_item_id (item_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Event table (no foreign key dependencies)
CREATE TABLE IF NOT EXISTS `event` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    date_start TIMESTAMP NULL,
    date_end TIMESTAMP NULL,
    overall_content TEXT,
    detail_content TEXT,
    discount BIGINT,
    avatar VARCHAR(255)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Event item table (depends on event, item)
CREATE TABLE IF NOT EXISTS `event_item` (
    event_id BIGINT,
    item_id BIGINT,
    PRIMARY KEY (event_id, item_id),
    UNIQUE KEY (item_id),
    FOREIGN KEY (event_id) REFERENCES `event`(id) ON DELETE CASCADE,
    FOREIGN KEY (item_id) REFERENCES `item`(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Blog table (uses SQLModelNew with UUID)
CREATE TABLE IF NOT EXISTS `blog` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    fake_id VARCHAR(255) UNIQUE NOT NULL,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    content TEXT,
    avatar VARCHAR(255),
    title VARCHAR(255),
    overall TEXT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Blog tag table (depends on blog)
CREATE TABLE IF NOT EXISTS `blog_tag` (
    blog_id BIGINT,
    tag VARCHAR(255),
    PRIMARY KEY (blog_id, tag),
    FOREIGN KEY (blog_id) REFERENCES `blog`(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Password recovery table (no foreign key dependencies)
CREATE TABLE IF NOT EXISTS `password_recovery` (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    status INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    email VARCHAR(100),
    slug VARCHAR(100),
    INDEX idx_password_recovery_slug (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- User like item table (depends on user, group_item)
CREATE TABLE IF NOT EXISTS `user_like_item` (
    user_id BIGINT,
    group_id BIGINT,
    PRIMARY KEY (user_id, group_id),
    FOREIGN KEY (user_id) REFERENCES `user`(id) ON DELETE CASCADE,
    FOREIGN KEY (group_id) REFERENCES `group_item`(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
