-- 创建数据库
CREATE DATABASE IF NOT EXISTS trade_system DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE trade_system;

-- ============================================================
-- 用户与角色
-- ============================================================
DROP TABLE IF EXISTS users;
CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL,
    role VARCHAR(50) NOT NULL,
    phone VARCHAR(20),
    email VARCHAR(100),
    status ENUM('active','frozen','inactive') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS roles;
CREATE TABLE roles (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    code VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    permissions JSON,
    status ENUM('enabled','disabled') DEFAULT 'enabled'
);

-- ============================================================
-- 客户与合作伙伴
-- ============================================================
DROP TABLE IF EXISTS customers;
CREATE TABLE customers (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    type ENUM('domestic','overseas') DEFAULT 'domestic',
    country VARCHAR(100),
    address TEXT,
    legal_rep VARCHAR(100),
    contacts JSON,
    credit_rating VARCHAR(20),
    payment_terms VARCHAR(100),
    currency VARCHAR(10) DEFAULT 'CNY',
    overdue_count INT DEFAULT 0,
    status ENUM('active','frozen','inactive','blacklisted') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS suppliers;
CREATE TABLE suppliers (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    type VARCHAR(50),
    contact_person VARCHAR(100),
    phone VARCHAR(20),
    email VARCHAR(100),
    address TEXT,
    bank_info JSON,
    status ENUM('active','frozen','inactive') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS factories;
CREATE TABLE factories (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    contact_person VARCHAR(100),
    phone VARCHAR(20),
    email VARCHAR(100),
    address TEXT,
    qualification_type VARCHAR(100),
    production_capacity VARCHAR(200),
    status ENUM('active','frozen','inactive') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS agencies;
CREATE TABLE agencies (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    type ENUM('agency','trading','forwarder') DEFAULT 'agency',
    contact_person VARCHAR(100),
    phone VARCHAR(20),
    email VARCHAR(100),
    address TEXT,
    qualification JSON,
    fee_items JSON,
    status ENUM('active','frozen','inactive') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS overseas_customers;
CREATE TABLE overseas_customers (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    country VARCHAR(100),
    address TEXT,
    contacts JSON,
    credit_rating VARCHAR(20),
    currency VARCHAR(10) DEFAULT 'USD',
    payment_terms VARCHAR(100),
    status ENUM('active','frozen','inactive') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS products;
CREATE TABLE products (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    model VARCHAR(200),
    hs_code VARCHAR(20),
    unit VARCHAR(20),
    category VARCHAR(100),
    specification JSON,
    status ENUM('active','inactive') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- ============================================================
-- 合同
-- ============================================================
DROP TABLE IF EXISTS export_sales_contracts;
CREATE TABLE export_sales_contracts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    contract_no VARCHAR(100) UNIQUE NOT NULL,
    customer_id INT,
    customer_name VARCHAR(200),
    currency VARCHAR(10) DEFAULT 'CNY',
    trade_terms VARCHAR(100),
    payment_method VARCHAR(100),
    total_amount DECIMAL(15,2) DEFAULT 0,
    delivery_date DATE,
    status ENUM('draft','pending_approval','approved','executing','completed','archived') DEFAULT 'draft',
    products JSON,
    attachments JSON,
    change_reason TEXT,
    adjustment_logs JSON,
    created_by VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS agency_export_agreements;
CREATE TABLE agency_export_agreements (
    id INT AUTO_INCREMENT PRIMARY KEY,
    agreement_no VARCHAR(100) UNIQUE NOT NULL,
    customer_id INT,
    customer_name VARCHAR(200),
    agency_id INT,
    agency_name VARCHAR(200),
    service_type VARCHAR(100),
    fee_rate DECIMAL(5,2) DEFAULT 0,
    currency VARCHAR(10) DEFAULT 'CNY',
    total_amount DECIMAL(15,2) DEFAULT 0,
    status ENUM('draft','pending_approval','approved','executing','completed','archived') DEFAULT 'draft',
    terms JSON,
    attachments JSON,
    created_by VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS purchase_contracts;
CREATE TABLE purchase_contracts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    contract_no VARCHAR(100) UNIQUE NOT NULL,
    supplier_id INT,
    supplier_name VARCHAR(200),
    factory_id INT,
    factory_name VARCHAR(200),
    currency VARCHAR(10) DEFAULT 'CNY',
    total_amount DECIMAL(15,2) DEFAULT 0,
    delivery_date DATE,
    status ENUM('draft','pending_approval','approved','executing','completed') DEFAULT 'draft',
    items JSON,
    created_by VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS purchase_applications;
CREATE TABLE purchase_applications (
    id INT AUTO_INCREMENT PRIMARY KEY,
    application_no VARCHAR(100) UNIQUE NOT NULL,
    order_no VARCHAR(100),
    product_name VARCHAR(200),
    quantity INT DEFAULT 0,
    status ENUM('draft','pending','approved') DEFAULT 'draft',
    remark TEXT,
    created_by VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS freight_forwarder_agreements;
CREATE TABLE freight_forwarder_agreements (
    id INT AUTO_INCREMENT PRIMARY KEY,
    agreement_no VARCHAR(100) UNIQUE NOT NULL,
    forwarder_id INT,
    forwarder_name VARCHAR(200),
    service_scope TEXT,
    fee_items JSON,
    validity_period VARCHAR(100),
    settlement_method VARCHAR(100),
    settlement_period INT,
    status ENUM('draft','effective','expired','terminated') DEFAULT 'draft',
    created_by VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- ============================================================
-- 订单
-- ============================================================
DROP TABLE IF EXISTS orders;
CREATE TABLE orders (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_no VARCHAR(100) UNIQUE NOT NULL,
    contract_id INT,
    contract_type VARCHAR(50),
    customer_id INT,
    customer_name VARCHAR(200),
    total_amount DECIMAL(15,2) DEFAULT 0,
    currency VARCHAR(10) DEFAULT 'CNY',
    status ENUM('Draft','PendingApproval','Approved','SOReleased','BookingSent','Executing','Shipped','InTransit','Arrived','Delivered','Completed','Archived') DEFAULT 'Draft',
    products JSON,
    tracking JSON,
    created_by VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS order_tracking;
CREATE TABLE order_tracking (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT NOT NULL,
    status VARCHAR(50),
    remark TEXT,
    operator VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS order_exceptions;
CREATE TABLE order_exceptions (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT NOT NULL,
    type VARCHAR(50),
    description TEXT,
    severity ENUM('low','medium','high','critical') DEFAULT 'medium',
    status ENUM('unresolved','processing','resolved') DEFAULT 'unresolved',
    resolved_at DATETIME,
    handler VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- ============================================================
-- 财务
-- ============================================================
DROP TABLE IF EXISTS finance_collections;
CREATE TABLE finance_collections (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT,
    amount DECIMAL(15,2) DEFAULT 0,
    currency VARCHAR(10) DEFAULT 'CNY',
    payment_method VARCHAR(50),
    collection_date DATE,
    status ENUM('pending','collected','confirmed') DEFAULT 'pending',
    remarks TEXT,
    created_by VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS finance_payments;
CREATE TABLE finance_payments (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT,
    supplier_id INT,
    amount DECIMAL(15,2) DEFAULT 0,
    currency VARCHAR(10) DEFAULT 'CNY',
    payment_method VARCHAR(50),
    payment_date DATE,
    status ENUM('pending_payment','paid','partial_paid') DEFAULT 'pending_payment',
    applicant VARCHAR(100),
    approver VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS finance_invoices;
CREATE TABLE finance_invoices (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT,
    type VARCHAR(50),
    invoice_no VARCHAR(100),
    amount DECIMAL(15,2) DEFAULT 0,
    currency VARCHAR(10) DEFAULT 'CNY',
    status ENUM('pending_issue','issued','certified') DEFAULT 'pending_issue',
    issued_date DATE,
    applicant VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS advance_applications;
CREATE TABLE advance_applications (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT,
    amount DECIMAL(15,2) DEFAULT 0,
    currency VARCHAR(10) DEFAULT 'CNY',
    reason TEXT,
    risk_level ENUM('low','medium','high') DEFAULT 'medium',
    status ENUM('pending','approved','rejected','disbursed','repaid') DEFAULT 'pending',
    applicant VARCHAR(100),
    approver VARCHAR(100),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS advance_ledger;
CREATE TABLE advance_ledger (
    id INT AUTO_INCREMENT PRIMARY KEY,
    application_id INT,
    amount DECIMAL(15,2) DEFAULT 0,
    repaid_amount DECIMAL(15,2) DEFAULT 0,
    interest DECIMAL(10,2) DEFAULT 0,
    status ENUM('active','settled','overdue') DEFAULT 'active',
    due_date DATE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS settlements;
CREATE TABLE settlements (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT,
    type VARCHAR(50),
    amount DECIMAL(15,2) DEFAULT 0,
    currency VARCHAR(10) DEFAULT 'CNY',
    status ENUM('pending','processing','settled') DEFAULT 'pending',
    applicant VARCHAR(100),
    settlement_date DATE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS settlement_records;
CREATE TABLE settlement_records (
    id INT AUTO_INCREMENT PRIMARY KEY,
    settlement_id INT,
    amount DECIMAL(15,2) DEFAULT 0,
    method VARCHAR(50),
    date DATE,
    status ENUM('pending','completed') DEFAULT 'pending',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS tax_refund_declarations;
CREATE TABLE tax_refund_declarations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT,
    declaration_no VARCHAR(100),
    amount DECIMAL(15,2) DEFAULT 0,
    status ENUM('ready_to_apply','tax_auditing','audit_passed','refunded','audit_rejected','withdrawn') DEFAULT 'ready_to_apply',
    tax_subject_id INT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS tax_refund_subjects;
CREATE TABLE tax_refund_subjects (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    tax_id VARCHAR(50),
    qualification_type VARCHAR(100),
    bank_info JSON,
    status ENUM('active','inactive') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- ============================================================
-- 物流与报关
-- ============================================================
DROP TABLE IF EXISTS logistics_entrustments;
CREATE TABLE logistics_entrustments (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT,
    forwarder_id INT,
    shipment_type VARCHAR(50),
    origin VARCHAR(200),
    destination VARCHAR(200),
    containers JSON,
    status ENUM('draft','submitted','confirmed','executing','completed') DEFAULT 'draft',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS logistics_bookings;
CREATE TABLE logistics_bookings (
    id INT AUTO_INCREMENT PRIMARY KEY,
    entrustment_id INT,
    booking_no VARCHAR(100),
    vessel VARCHAR(100),
    voyage VARCHAR(50),
    etd DATE,
    eta DATE,
    status ENUM('booking','confirmed','departed','arrived') DEFAULT 'booking',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS packing_lists;
CREATE TABLE packing_lists (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT,
    container_no VARCHAR(50),
    seal_no VARCHAR(50),
    goods JSON,
    gross_weight DECIMAL(10,2) DEFAULT 0,
    net_weight DECIMAL(10,2) DEFAULT 0,
    volume DECIMAL(10,2) DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS logistics_tracking;
CREATE TABLE logistics_tracking (
    id INT AUTO_INCREMENT PRIMARY KEY,
    shipment_id INT,
    location VARCHAR(200),
    status VARCHAR(50),
    timestamp DATETIME,
    remark TEXT
);

DROP TABLE IF EXISTS customs_entrustments;
CREATE TABLE customs_entrustments (
    id INT AUTO_INCREMENT PRIMARY KEY,
    order_id INT,
    customs_agent VARCHAR(200),
    declaration_type VARCHAR(50),
    port VARCHAR(100),
    status ENUM('draft','submitted','processing','completed') DEFAULT 'draft',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS customs_declarations;
CREATE TABLE customs_declarations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    entrustment_id INT,
    declaration_no VARCHAR(100),
    items JSON,
    status ENUM('Draft','Declared','Released','Exception') DEFAULT 'Draft',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- ============================================================
-- 系统
-- ============================================================
DROP TABLE IF EXISTS system_logs;
CREATE TABLE system_logs (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT,
    action VARCHAR(100),
    module VARCHAR(50),
    detail TEXT,
    ip VARCHAR(50),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS dictionaries;
CREATE TABLE dictionaries (
    id INT AUTO_INCREMENT PRIMARY KEY,
    type VARCHAR(50) NOT NULL,
    code VARCHAR(50) NOT NULL,
    label VARCHAR(200),
    value VARCHAR(200),
    sort INT DEFAULT 0,
    status ENUM('enabled','disabled') DEFAULT 'enabled'
);

DROP TABLE IF EXISTS documents;
CREATE TABLE documents (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    type VARCHAR(50),
    category VARCHAR(50),
    file_path VARCHAR(500),
    file_size BIGINT DEFAULT 0,
    upload_user VARCHAR(100),
    status ENUM('active','archived') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS parameters;
CREATE TABLE parameters (
    id INT AUTO_INCREMENT PRIMARY KEY,
    `key` VARCHAR(100) UNIQUE NOT NULL,
    value TEXT,
    description TEXT,
    module VARCHAR(50)
);

DROP TABLE IF EXISTS templates;
CREATE TABLE templates (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    type VARCHAR(50),
    content JSON,
    status ENUM('active','inactive') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS approvals;
CREATE TABLE approvals (
    id INT AUTO_INCREMENT PRIMARY KEY,
    type VARCHAR(50),
    ref_id INT,
    applicant VARCHAR(100),
    current_step INT DEFAULT 1,
    steps JSON,
    status ENUM('pending','approved','rejected','cancelled') DEFAULT 'pending',
    result TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS credit_records;
CREATE TABLE credit_records (
    id INT AUTO_INCREMENT PRIMARY KEY,
    customer_id INT,
    type VARCHAR(50),
    amount DECIMAL(15,2) DEFAULT 0,
    overdue_days INT DEFAULT 0,
    status ENUM('normal','warning','danger') DEFAULT 'normal',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS evaluations;
CREATE TABLE evaluations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    partner_id INT,
    partner_type VARCHAR(50),
    order_id INT,
    dimensions JSON,
    overall_score DECIMAL(3,1) DEFAULT 0,
    evaluator VARCHAR(100),
    remark TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS followups;
CREATE TABLE followups (
    id INT AUTO_INCREMENT PRIMARY KEY,
    customer_id INT,
    type VARCHAR(50),
    content TEXT,
    next_date DATE,
    operator VARCHAR(100),
    status ENUM('pending','completed') DEFAULT 'pending',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

DROP TABLE IF EXISTS merchant_management;
CREATE TABLE merchant_management (
    id INT AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    type VARCHAR(50),
    contact_person VARCHAR(100),
    phone VARCHAR(20),
    email VARCHAR(100),
    address TEXT,
    status ENUM('active','frozen','inactive') DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- ============================================================
-- 初始数据 - 角色
-- ============================================================
INSERT INTO roles (name, code, description, permissions, status) VALUES
('系统管理员', 'admin', '系统最高权限管理员', '["*"]', 'enabled'),
('工厂', 'factory', '工厂对接人员', '["order:view","contract:view","logistics:view"]', 'enabled'),
('代理', 'agency', '代理公司人员', '["order:view","contract:view","agency:*"]', 'enabled'),
('业务员', 'sales', '销售业务人员', '["order:*","contract:*","customer:*","finance:view"]', 'enabled'),
('财务', 'finance', '财务管理', '["finance:*","order:view","contract:view"]', 'enabled'),
('采购', 'purchasing', '采购管理', '["purchase:*","supplier:*","factory:view"]', 'enabled'),
('会计', 'accountant', '会计核算', '["finance:view","invoice:*","settlement:view"]', 'enabled'),
('出纳', 'cashier', '出纳管理', '["finance:view","payment:*","collection:*"]', 'enabled'),
('审批', 'approver', '审批管理', '["approval:*","order:view","contract:view"]', 'enabled'),
('物流专员', 'logistics_specialist', '物流与货运管理', '["logistics:*","booking:*","packing:*"]', 'enabled'),
('报关员', 'customs', '报关管理', '["customs:*","declaration:*"]', 'enabled');

-- ============================================================
-- 初始数据 - 用户 (密码: 123456)
-- ============================================================
INSERT INTO users (username, password_hash, name, role, phone, email, status) VALUES
('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '系统管理员', 'admin', '13800000001', 'admin@trade.com', 'active'),
('sales01', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '张业务', 'sales', '13800000002', 'sales01@trade.com', 'active'),
('manager01', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '李主管', 'sales', '13800000003', 'manager01@trade.com', 'active'),
('risk01', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '王风控', 'finance', '13800000004', 'risk01@trade.com', 'active'),
('zhangsan', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '张三', 'purchasing', '13800000005', 'zhangsan@trade.com', 'active'),
('lisi', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '李四', 'finance', '13800000006', 'lisi@trade.com', 'active'),
('wangwu', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '王五', 'factory', '13800000007', 'wangwu@trade.com', 'active'),
('logistics01', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '赵物流', 'logistics_specialist', '13800000008', 'logistics01@trade.com', 'active'),
('customs01', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '孙报关', 'customs', '13800000009', 'customs01@trade.com', 'active'),
('cashier01', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '周出纳', 'cashier', '13800000010', 'cashier01@trade.com', 'active');

-- ============================================================
-- 初始数据 - 客户
-- ============================================================
INSERT INTO customers (code, name, type, country, address, legal_rep, contacts, credit_rating, payment_terms, currency, overdue_count, status) VALUES
('CUS001', '上海贸易有限公司', 'domestic', '中国', '上海市浦东新区陆家嘴金融中心88号', '张明', '[{"name":"张明","phone":"021-68888888","email":"zhangming@shtrade.com","position":"总经理"}]', 'A', 'T/T 30天', 'CNY', 0, 'active'),
('CUS002', '深圳科技有限公司', 'domestic', '中国', '深圳市南山区科技园南区100号', '李华', '[{"name":"李华","phone":"0755-86666666","email":"lihua@sztech.com","position":"采购总监"}]', 'B+', 'T/T 45天', 'CNY', 1, 'active'),
('CUS003', 'Global Trading Inc.', 'overseas', '美国', '123 Wall Street, New York, NY 10005', 'John Smith', '[{"name":"John Smith","phone":"+1-212-555-0100","email":"john@globaltrading.com","position":"CEO"}]', 'A', 'L/C 60天', 'USD', 0, 'active'),
('CUS004', 'Europa Handels GmbH', 'overseas', '德国', 'Berliner Str. 45, 10115 Berlin', 'Hans Mueller', '[{"name":"Hans Mueller","phone":"+49-30-5555-0100","email":"hans@europahandel.de","position":"Managing Director"}]', 'A-', 'T/T 30天', 'EUR', 0, 'active'),
('CUS005', '东京商事株式会社', 'overseas', '日本', '東京都千代田区丸の内1-1-1', '田中太郎', '[{"name":"田中太郎","phone":"+81-3-5555-0100","email":"tanaka@tokyoshoji.jp","position":"取締役"}]', 'B+', 'L/C 90天', 'JPY', 2, 'active');

-- ============================================================
-- 初始数据 - 供应商
-- ============================================================
INSERT INTO suppliers (code, name, type, contact_person, phone, email, address, bank_info, status) VALUES
('SUP001', '浙江鑫达纺织有限公司', '原材料', '陈鑫', '0571-88888888', 'chenxin@xinda.com', '浙江省杭州市萧山区工业园88号', '{"bank":"中国工商银行","account":"1202000000001234567","name":"浙江鑫达纺织有限公司"}', 'active'),
('SUP002', '江苏恒力化工集团', '化工原料', '王恒', '0512-66666666', 'wangheng@hengli.com', '江苏省苏州市吴江区经济开发区100号', '{"bank":"中国建设银行","account":"3202000000002345678","name":"江苏恒力化工集团"}', 'active'),
('SUP003', '广东美的机电科技', '机电设备', '刘美', '0757-22222222', 'liumei@midea.com', '广东省佛山市顺德区北滘镇美的大道', '{"bank":"中国农业银行","account":"4402000000003456789","name":"广东美的机电科技"}', 'active');

-- ============================================================
-- 初始数据 - 工厂
-- ============================================================
INSERT INTO factories (code, name, contact_person, phone, email, address, qualification_type, production_capacity, status) VALUES
('FAC001', '东莞伟业制造厂', '赵伟', '0769-11111111', 'zhaowei@weiye.com', '广东省东莞市长安镇工业区1号', 'ISO9001/ISO14001', '月产能5000吨', 'active'),
('FAC002', '宁波永盛服饰有限公司', '钱永', '0574-33333333', 'qianyong@yongsheng.com', '浙江省宁波市鄞州区投资创业中心', 'ISO9001/BSCI', '月产能20万件', 'active'),
('FAC003', '青岛海信电器有限公司', '孙海', '0532-55555555', 'sunhai@hisense.com', '山东省青岛市崂山区海信大道', 'ISO9001/3C认证', '月产能10万台', 'active');

-- ============================================================
-- 初始数据 - 产品
-- ============================================================
INSERT INTO products (code, name, model, hs_code, unit, category, specification, status) VALUES
('PRD001', '纯棉T恤', 'CT-TS001', '61091000', '件', '服装', '{"material":"100%棉","sizes":["S","M","L","XL"],"colors":["白","黑","蓝"]}', 'active'),
('PRD002', 'LED显示屏', 'LED-P3', '85286000', '台', '电子设备', '{"pixel_pitch":"3mm","resolution":"1920x1080","brightness":"5000cd/m²"}', 'active'),
('PRD003', '化工染料R-200', 'R-200', '32041700', '千克', '化工', '{"purity":"99.5%","package":"25kg/桶","color":"红色"}', 'active'),
('PRD004', '不锈钢厨具套装', 'SS-CK10', '82159900', '套', '五金', '{"material":"304不锈钢","pieces":10,"box_size":"45x30x15cm"}', 'active'),
('PRD005', '家用空调', 'AC-SPLIT-1.5P', '84151021', '台', '电器', '{"type":"分体壁挂式","capacity":"1.5匹","refrigerant":"R410A"}', 'active');

-- ============================================================
-- 初始数据 - 代理
-- ============================================================
INSERT INTO agencies (code, name, type, contact_person, phone, email, address, qualification, fee_items, status) VALUES
('AGY001', '中远海运代理有限公司', 'forwarder', '周海', '021-58888888', 'zhouhai@cosco.com', '上海市虹口区东大名路700号', '{"type":"国际货运代理","cert_no":"SH-FW-2024001"}', '[{"name":"海运费","rate":"USD 1200/柜"},{"name":"报关费","rate":"CNY 300/票"}]', 'active'),
('AGY002', '上海外代理进出口有限公司', 'agency', '吴代', '021-56666666', 'wudai@shagency.com', '上海市黄浦区延安东路100号', '{"type":"外贸代理","cert_no":"SH-AG-2024001"}', '[{"name":"代理费","rate":"1.5%"},{"name":"银行手续费","rate":"0.1%"}]', 'active'),
('AGY003', '顺丰国际物流有限公司', 'trading', '郑顺', '0755-88888888', 'zhengshun@sf-intl.com', '深圳市宝安区机场物流园', '{"type":"综合物流","cert_no":"SZ-TR-2024001"}', '[{"name":"空运费","rate":"USD 5/kg"},{"name":"仓储费","rate":"CNY 2/天/托"}]', 'active');

-- ============================================================
-- 初始数据 - 海外客户
-- ============================================================
INSERT INTO overseas_customers (code, name, country, address, contacts, credit_rating, currency, payment_terms, status) VALUES
('OC001', 'Global Trading Inc.', '美国', '123 Wall Street, New York, NY 10005', '[{"name":"John Smith","phone":"+1-212-555-0100","email":"john@globaltrading.com"}]', 'A', 'USD', 'L/C 60天', 'active'),
('OC002', 'Europa Handels GmbH', '德国', 'Berliner Str. 45, 10115 Berlin', '[{"name":"Hans Mueller","phone":"+49-30-5555-0100","email":"hans@europahandel.de"}]', 'A-', 'EUR', 'T/T 30天', 'active'),
('OC003', '東京商事株式会社', '日本', '東京都千代田区丸の内1-1-1', '[{"name":"田中太郎","phone":"+81-3-5555-0100","email":"tanaka@tokyoshoji.jp"}]', 'B+', 'JPY', 'L/C 90天', 'active');

-- ============================================================
-- 初始数据 - 字典
-- ============================================================
INSERT INTO dictionaries (type, code, label, value, sort, status) VALUES
('trade_terms', 'FOB', 'FOB-离岸价', 'FOB', 1, 'enabled'),
('trade_terms', 'CIF', 'CIF-到岸价', 'CIF', 2, 'enabled'),
('trade_terms', 'CFR', 'CFR-成本加运费', 'CFR', 3, 'enabled'),
('trade_terms', 'EXW', 'EXW-工厂交货', 'EXW', 4, 'enabled'),
('trade_terms', 'DDP', 'DDP-完税后交货', 'DDP', 5, 'enabled'),
('payment_method', 'T/T', '电汇', 'T/T', 1, 'enabled'),
('payment_method', 'L/C', '信用证', 'L/C', 2, 'enabled'),
('payment_method', 'D/P', '付款交单', 'D/P', 3, 'enabled'),
('payment_method', 'D/A', '承兑交单', 'D/A', 4, 'enabled'),
('currency', 'CNY', '人民币', 'CNY', 1, 'enabled'),
('currency', 'USD', '美元', 'USD', 2, 'enabled'),
('currency', 'EUR', '欧元', 'EUR', 3, 'enabled'),
('currency', 'JPY', '日元', 'JPY', 4, 'enabled'),
('currency', 'GBP', '英镑', 'GBP', 5, 'enabled'),
('currency', 'HKD', '港币', 'HKD', 6, 'enabled'),
('shipment_type', 'FCL', '整柜', 'FCL', 1, 'enabled'),
('shipment_type', 'LCL', '拼柜', 'LCL', 2, 'enabled'),
('shipment_type', 'AIR', '空运', 'AIR', 3, 'enabled'),
('container_type', "20GP", "20尺平柜", "20GP", 1, 'enabled'),
('container_type', "40GP", "40尺平柜", "40GP", 2, 'enabled'),
('container_type', "40HQ", "40尺高柜", "40HQ", 3, 'enabled');

-- ============================================================
-- 初始数据 - 示例合同
-- ============================================================
INSERT INTO export_sales_contracts (contract_no, customer_id, customer_name, currency, trade_terms, payment_method, total_amount, delivery_date, status, products, created_by) VALUES
('ESC-2024-001', 1, '上海贸易有限公司', 'CNY', 'FOB', 'T/T', 580000.00, '2024-06-30', 'executing', '[{"product_id":1,"product_name":"纯棉T恤","quantity":10000,"unit_price":28,"amount":280000},{"product_id":4,"product_name":"不锈钢厨具套装","quantity":2000,"unit_price":150,"amount":300000}]', 'sales01'),
('ESC-2024-002', 3, 'Global Trading Inc.', 'USD', 'CIF', 'L/C', 156000.00, '2024-07-15', 'approved', '[{"product_id":2,"product_name":"LED显示屏","quantity":100,"unit_price":1200,"amount":120000},{"product_id":5,"product_name":"家用空调","quantity":200,"unit_price":180,"amount":36000}]', 'sales01');

INSERT INTO purchase_contracts (contract_no, supplier_id, supplier_name, factory_id, factory_name, currency, total_amount, delivery_date, status, items, created_by) VALUES
('PC-2024-001', 1, '浙江鑫达纺织有限公司', 2, '宁波永盛服饰有限公司', 'CNY', 280000.00, '2024-05-30', 'executing', '[{"product_name":"纯棉T恤面料","quantity":12000,"unit_price":15,"amount":180000},{"product_name":"辅料","quantity":10000,"unit_price":10,"amount":100000}]', 'zhangsan'),
('PC-2024-002', 3, '广东美的机电科技', 3, '青岛海信电器有限公司', 'CNY', 360000.00, '2024-06-15', 'approved', '[{"product_name":"家用空调配件","quantity":200,"unit_price":1800,"amount":360000}]', 'zhangsan');

-- ============================================================
-- 初始数据 - 示例订单
-- ============================================================
INSERT INTO orders (order_no, contract_id, contract_type, customer_id, customer_name, total_amount, currency, status, products, created_by) VALUES
('ORD-2024-001', 1, 'export_sales', 1, '上海贸易有限公司', 580000.00, 'CNY', 'Executing', '[{"product_id":1,"product_name":"纯棉T恤","quantity":10000,"unit_price":28,"amount":280000},{"product_id":4,"product_name":"不锈钢厨具套装","quantity":2000,"unit_price":150,"amount":300000}]', 'sales01'),
('ORD-2024-002', 2, 'export_sales', 3, 'Global Trading Inc.', 156000.00, 'USD', 'Approved', '[{"product_id":2,"product_name":"LED显示屏","quantity":100,"unit_price":1200,"amount":120000},{"product_id":5,"product_name":"家用空调","quantity":200,"unit_price":180,"amount":36000}]', 'sales01'),
('ORD-2024-003', NULL, 'domestic', 2, '深圳科技有限公司', 45000.00, 'CNY', 'SOReleased', '[{"product_id":3,"product_name":"化工染料R-200","quantity":300,"unit_price":150,"amount":45000}]', 'sales01');

-- ============================================================
-- 初始数据 - 系统日志
-- ============================================================
INSERT INTO system_logs (user_id, action, module, detail, ip) VALUES
(1, 'LOGIN', 'auth', '管理员登录系统', '127.0.0.1'),
(2, 'CREATE', 'contract', '创建出口销售合同 ESC-2024-001', '192.168.1.100'),
(2, 'CREATE', 'order', '创建订单 ORD-2024-001', '192.168.1.100'),
(2, 'CREATE', 'order', '创建订单 ORD-2024-002', '192.168.1.100'),
(5, 'CREATE', 'purchase', '创建采购合同 PC-2024-001', '192.168.1.101');
