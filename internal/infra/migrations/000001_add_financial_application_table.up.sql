CREATE TABLE accounts(
  account_id BIGSERIAL PRIMARY KEY,
  document_number VARCHAR(20) NOT NULL UNIQUE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE operation_types(
  operation_type_id BIGSERIAL PRIMARY KEY,
  description VARCHAR(255) NOT NULL,
  type CHAR(10) NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO operation_types (description, type) VALUES
('PURCHASE', 'debit'),
('INSTALLMENT_PURCHASE', 'debit'),
('WITHDRAWAL', 'debit'),
('PAYMENT', 'credit');

CREATE TABLE transactions(
  transaction_id BIGSERIAL PRIMARY KEY,
  account_id BIGINT NOT NULL,
  operation_type_id BIGINT NOT NULL,
  amount BIGINT NOT NULL, -- Amount in cents (minor units) to avoid floating point issues
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_transactions_account_id FOREIGN KEY (account_id) REFERENCES accounts(account_id),
  CONSTRAINT fk_transactions_operation_type_id FOREIGN KEY (operation_type_id) REFERENCES operation_types(operation_type_id)
);