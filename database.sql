CREATE DATABASE db_pt_xyz_golang_mahbubi;
USE db_pt_xyz_golang_mahbubi;

CREATE TABLE konsumen (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,

    nik VARCHAR(20) NOT NULL UNIQUE,
    full_name VARCHAR(150) NOT NULL,
    legal_name VARCHAR(150) NOT NULL,

    tempat_lahir VARCHAR(100) NOT NULL,
    tanggal_lahir DATE NOT NULL,

    gaji DECIMAL(15,2) NOT NULL DEFAULT 0.00,

    foto_ktp VARCHAR(255) DEFAULT NULL,
    foto_selfie VARCHAR(255) DEFAULT NULL,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP
);


CREATE TABLE customer_limits (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,

    customer_id BIGINT UNSIGNED NOT NULL,
    tenor_months INT NOT NULL,

    limit_amount DECIMAL(15,2) NOT NULL DEFAULT 0,
    used_amount DECIMAL(15,2) NOT NULL DEFAULT 0,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_limit_customer
        FOREIGN KEY (customer_id)
        REFERENCES konsumen(id),

    UNIQUE KEY unique_customer_tenor (
        customer_id,
        tenor_months
    ),

    CHECK (tenor_months IN (1, 2, 3, 6)),
    CHECK (limit_amount >= 0),
    CHECK (used_amount >= 0),
    CHECK (used_amount <= limit_amount)
);

CREATE TABLE transaksi (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,

    contract_number VARCHAR(50) NOT NULL UNIQUE,

    customer_id BIGINT UNSIGNED NOT NULL,
    tenor_months INT NOT NULL,

    otr DECIMAL(15,2) NOT NULL,
    admin_fee DECIMAL(15,2) NOT NULL DEFAULT 0,
    installment_amount DECIMAL(15,2) NOT NULL,
    interest_amount DECIMAL(15,2) NOT NULL DEFAULT 0,

    asset_name VARCHAR(150) NOT NULL,
    asset_category ENUM(
        'WHITE_GOODS',
        'MOTOR',
        'MOBIL'
    ) NOT NULL,

    transaction_channel ENUM(
        'PT_XYZ',
        'ECOMMERCE',
        'DEALER'
    ) NOT NULL,

    status ENUM(
        'PENDING',
        'APPROVED',
        'CANCELLED'
    ) NOT NULL DEFAULT 'PENDING',

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_transaction_customer
        FOREIGN KEY (customer_id)
        REFERENCES konsumen(id),

    INDEX idx_customer_id (customer_id),
    INDEX idx_transaction_status (status)
);

CREATE TABLE transaksi_detail (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,

    transaction_id BIGINT UNSIGNED NOT NULL,

    description VARCHAR(255) DEFAULT NULL,
    quantity INT NOT NULL DEFAULT 1,
    unit_price DECIMAL(15,2) NOT NULL,

    subtotal DECIMAL(15,2) NOT NULL,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_detail_transaction
        FOREIGN KEY (transaction_id)
        REFERENCES transactions(id)
        ON DELETE CASCADE
);

CREATE TABLE user (
    -> id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    -> 
    -> username VARCHAR(100) NOT NULL UNIQUE,
    -> email VARCHAR(150) NOT NULL UNIQUE,
    -> password VARCHAR(255) NOT NULL,
    -> 
    -> role ENUM(
    -> 'ADMIN',
    -> 'USER'
    -> ) NOT NULL DEFAULT 'USER',
    -> 
    -> created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    -> updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    -> ON UPDATE CURRENT_TIMESTAMP
    -> );

CREATE TABLE transaksi_detail (
    ->     id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    -> 
    ->     transaction_id BIGINT UNSIGNED NOT NULL,
    -> 
    ->     description VARCHAR(255) DEFAULT NULL,
    ->     quantity INT NOT NULL DEFAULT 1,
    ->     unit_price DECIMAL(15,2) NOT NULL,
    ->     subtotal DECIMAL(15,2) NOT NULL,
    -> 
    ->     created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    -> 
    ->     INDEX idx_transaction_id (transaction_id),
    -> 
    ->     CONSTRAINT fk_detail_transaction
    ->         FOREIGN KEY (transaction_id)
    ->         REFERENCES transaksi(id)
    ->         ON DELETE CASCADE
    -> ) ENGINE=InnoDB;