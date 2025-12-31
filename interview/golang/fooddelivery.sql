/*
system design :
requirements:
functional requirement:
1. Users can search restaurant and browse menu
2. User can place orders and track delivery status in real time
3. restuarant can accept/reject orders and update order status
4. delivery partners can accept orders, navigate, and update order status
5. payment can be processed securely
6. Users can rate restaurants and delivery partners and menu items

non functional requirements are:

scalability: handle million of users and orders
low latency: real time update for order and tracking
high availability: 99.99% uptime
security : secure payment and user data
data consistency: order should never be lost

*/

/*
System components

1. User service
 * Handle user authentication profile management
 * Uses JWT based authentication
 * Store user preference saved address
2. Restaurant service
 * Manages restaurant data,menus,availaibilty
 * store restaurant rating and &reviews
 * handle dynamic pricing & offers

3. Order service
 * manages order placement status updates
 * ensures data consistency using matching algorithms
 * real time tracking using gps/websockets
 *optimized routes using google map api

 4. Payment services
   * process payment securely
   * support multiple payment methods(CARD,upi,wallets)
   * handle refunds & fraud detection
 6. Notification services
 * send order update via sms push and email
 * use SNS(Simple notification service )
 * ensure real time alets for cricitcal updates


*/

/*Schema*/
/*user table*/

CREATE TABLE Users{
    user_id UUID PRIMARY KEY,
    name VARCHAR(255),
    email VARCHAR(225) UNIQUE,
    phone_number VARCHAR(15),
    address TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
}

/*restaurant*/
CREATE TABLE Restaurant{
    restaurant_id UUID PRIMARY KEY,
    name VARCHAR(255),
    address TEXT,
    phone_number VARCHAR(15),
    rating DECIMAL(3,2),
    cuisine VARCHAR(100),
    is_open BOOLEAN DEFAULT TRUE
}

/*Menu Items table*/

CREATE MENU_ITEMS{
    item_id UUID PRIMARY KEY,
    restuarant_id UUID REFERENCES Restaurant(restaurant_id),
    name VARCHAR(255),
    price DECIMAL(10,2),
    description TEXT,
    rating DECIMAL(3,2)
    is_available BOOLEAN DEFAULT TRUE
}


/*Order table*/

CREATE TABLE Orders{
    order_id UUID PRIMARY KEY,
    user_id UUID REFERENCES Users(user_id),
    restaurant_id UUID REFERENCES Restaurant(restaurant_id),
    total_amount DECIMAL (10,2),
    status VARCHAR CHECK (status IN ('pending','preparing','out for delivery','delivered','canceled'))
    created_at TIMESTAMP DEFAULT NOW()
}

/*Order item table*/

CREATE TABLE order_items{
    order_item_id UUID PRIMARY KEY,
    order_id UUID  REFERENCES Orders(order_id),
    item_id UUID REFERENCES MENU_ITEMS(item_id),
    quantity INT,
    price DECIMAL(10,2)
}
/*Delivery Partener*/
CREATE TABLE Delivery_Partners (
    delivery_partner_id UUID PRIMARY KEY,
    name VARCHAR(255),
    phone_number VARCHAR(15),
    vehicle_type VARCHAR(50),
    current_location GEOGRAPHY(POINT),
    is_available BOOLEAN DEFAULT TRUE
);

/*Payment Table*/

CREATE TABLE payments{
    payment_id UUID Primary KEY,
    order_id UUID REFERENCES Order(order_id)
    user_id UUID REFERENCES Users(user_id),
    amount DECIMAL(10,2),
    status VARCHAR(50) CHECK (status IN("PENDING","COMPLETED","FAILED","REFUNDED"))
    payment_method VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW()
}