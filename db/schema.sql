CREATE DATABASE IF NOT EXISTS fraud_sense_db
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_unicode_ci;

USE fraud_sense_db;


CREATE TABLE IF NOT EXISTS transactions (
    id               BIGINT UNSIGNED    NOT NULL AUTO_INCREMENT,

    transaction_id   VARCHAR(64)        NOT NULL,

    amount           DECIMAL(12, 2)     NOT NULL,
    merchant         VARCHAR(255)       NOT NULL DEFAULT '',
    card_last4       CHAR(4)            NOT NULL DEFAULT '',

    confidence_score DOUBLE             NOT NULL COMMENT 'P(fraud) in [0, 1]',
    status           ENUM('Legitimate', 'Fraud')
                                        NOT NULL,

    created_at       TIMESTAMP          NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       TIMESTAMP          NOT NULL DEFAULT CURRENT_TIMESTAMP
                                        ON UPDATE CURRENT_TIMESTAMP,

    PRIMARY KEY (id),
    UNIQUE  KEY uq_transaction_id (transaction_id),
    INDEX   idx_status            (status),
    INDEX   idx_created_at        (created_at)
) ENGINE=InnoDB
  DEFAULT CHARSET=utf8mb4
  COLLATE=utf8mb4_unicode_ci
  COMMENT='Fraud evaluation log for all processed transactions';


CREATE OR REPLACE VIEW fraud_summary AS
SELECT
    DATE(created_at)            AS day,
    COUNT(*)                    AS total_transactions,
    SUM(status = 'Fraud')       AS fraud_count,
    SUM(status = 'Legitimate')  AS legitimate_count,
    ROUND(AVG(confidence_score), 4) AS avg_confidence
FROM transactions
GROUP BY DATE(created_at)
ORDER BY day DESC;
