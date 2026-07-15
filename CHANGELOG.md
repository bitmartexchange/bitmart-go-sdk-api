Changelog
=========================


### v1.8.0 Release
#### New Features
- New
  - `/account/v1/get-deposit-account` Get Default Deposit Account (KEYED)
  - `/account/v1/set-deposit-account` Set Deposit Account (SIGNED)
  - `/account/v1/transfer` Funding Account Transfer (SIGNED)
  - `/uapi-key/v1/account/info` Get Account Info (KEYED)
  - `/contract/private/close-all-position` Close All Positions (SIGNED)
  - `/contract/private/account/v1/transfer` Funding Account Transfer (SIGNED)
- Update
  - `/account/v1/withdraw/apply` Withdraw (SIGNED): Add new request field **sourceAccount**


### v1.7.0 Release
#### New Features
- New
  - `/newearn/cloud/v1/earn` Get Finance Account Savings Holdings (KEYED)
  - `/newearn/cloud/v1/saving/product` Get Flexible Savings Product List (KEYED)
  - `/newearn/cloud/v1/saving/subscribe` Subscribe Flexible Savings (SIGNED)
  - `/newearn/cloud/v1/saving/redeem` Redeem Flexible Savings (SIGNED)
  - `/newearn/cloud/v1/saving/earn` Get Flexible Savings Holdings (KEYED)
  - `/newearn/cloud/v1/saving/record` Get Flexible Savings History Records (KEYED)
  - `/newearn/cloud/v1/saving/fixed/product` Get Fixed Savings Product List (KEYED)
  - `/newearn/cloud/v1/saving/fixed/subscribe` Subscribe Fixed Savings (SIGNED)
  - `/newearn/cloud/v1/saving/fixed/earn` Get Fixed Savings Holdings (KEYED)
  - `/newearn/cloud/v1/saving/fixed/record` Get Fixed Savings History Records (KEYED)
  - `/newearn/cloud/v1/saving/fixed/redeem` Early Redeem Fixed Savings (SIGNED)
  - `/newearn/cloud/v1/saving/fixed/subscribe/operate` Modify Fixed Savings Auto-Renewal (SIGNED)
  - `/newearn/cloud/v1/saving/subscribe/batch/operate` Enable/Disable Auto Savings (SIGNED)
  - `/newearn/cloud/v1/saving/subscribe/batch` Get Global Auto Savings Status (KEYED)
  - `/newearn/cloud/v1/saving/subscribe/operate` Enable/Disable Flexible Auto-Subscribe (SIGNED)
  - `/newearn/cloud/v1/saving/subscribe/status` Get Flexible Auto-Subscribe Status (KEYED)


### v1.6.0 Release
#### New Features
- New
  - `/account/sub-account/main/v1/sub-to-main` Sub-Account to Main-Account (For Main Account) (SIGNED)
  - `/account/sub-account/sub/v1/sub-to-main` Sub-Account to Main-Account (For Sub-Account) (SIGNED)
  - `/account/sub-account/main/v1/main-to-sub` Main-Account to Sub-Account (For Main Account) (SIGNED)
  - `/account/sub-account/main/v1/sub-to-sub` Sub-Account to Sub-Account (For Main Account) (SIGNED)
  - `/account/sub-account/main/v1/transfer-list` Get Sub-Account Transfer History (For Main Account) (KEYED)
  - `/account/sub-account/v1/transfer-history` Get Account Transfer History (For Main and Sub-Account) (KEYED)
  - `/account/sub-account/main/v1/wallet` Get Sub-Account Spot Wallet Balance (For Main Account) (KEYED)
  - `/account/sub-account/main/v1/subaccount-list` Get Sub-Account List (For Main Account) (KEYED)
  - `/account/contract/sub-account/main/v1/sub-to-main` Sub-Account to Main-Account (For Main Account) (SIGNED)
  - `/account/contract/sub-account/main/v1/main-to-sub` Main-Account to Sub-Account (For Main Account) (SIGNED)
  - `/account/contract/sub-account/sub/v1/sub-to-main` Sub-Account to Main-Account (For Sub-Account) (SIGNED)
  - `/account/contract/sub-account/main/v1/wallet` Get Sub-Account Contract Wallet Balance (For Main Account) (KEYED)
  - `/account/contract/sub-account/main/v1/transfer-list` Get Sub-Account Transfer History (For Main Account) (KEYED)
  - `/account/contract/sub-account/v1/transfer-history` Get Account Transfer History (For Main and Sub-Account) (KEYED)


### v1.5.0 Release
#### New Features
- New
  - `/spot/v4/algo/submit_order` Submit Algo Order(v4) (SIGNED)
  - `/spot/v4/algo/cancel_order` Cancel Algo Order(v4) (SIGNED)
  - `/spot/v4/algo/cancel_all` Cancel All Algo Orders(v4) (SIGNED)
  - `/spot/v4/query/algo/order` Query Algo Order By orderId(v4) (SIGNED)
  - `/spot/v4/query/algo/client-order` Query Algo Order By clientOrderId(v4) (SIGNED)
  - `/spot/v4/query/algo/open-orders` Query Algo Open Orders(v4) (SIGNED)
  - `/spot/v4/query/algo/history-orders` Query Algo History Orders(v4) (SIGNED)
  - `spot/bookTicker:{symbol}` [WebSocket] Public Best Order (Book Ticker) Channel
  - `/contract/public/funding-rate-v2` Get Current Funding Rate V2
  - `/contract/private/auto_repayment` Get Auto Repayment Records (KEYED)
  - `/contract/private/cross_collateral/interest_log` Get Cross Collateral Interest Log (KEYED)
  - `/contract/private/affiliate/rebate-list` Get Affiliate Rebate List (KEYED)
  - `/contract/private/affiliate/trade-list` Get Affiliate Trade List (KEYED)
  - `/contract/private/affiliate/rebate-user` Get Affiliate Rebate of a Single User (KEYED)
  - `/contract/private/affiliate/rebate-api` Get Affiliate API Rebate of a Single User (KEYED)
  - `/contract/private/affiliate/invite-check` Check Whether a User Is Invited (KEYED)
  - `/contract/private/affiliate/rebate-inviteUser` Get Invited Customer Rebate List (KEYED)
  - `/contract/private/affiliate/deposit-withdrawal-list` Get Invited Users Deposit/Withdraw List (KEYED)
  - `/contract/private/affiliate/aff-customer-info` Get Invited User Futures Account Info (KEYED)
  - `/contract/private/claim` Claim Demo Trading Assets (SIGNED)
- Update
  - `/contract/private/trades` Get Order Trade (KEYED): Add new request field **order_id** and **client_order_id**
#### Improvements
- Unit tests now load credentials from a project `.env` file (git-ignored) via `GetDefaultConfig` in `cloud_client_test.go`.
  Supported keys: `BITMART_API_KEY`, `BITMART_SECRET_KEY`, `BITMART_MEMO`, and optional `BITMART_API_URL` (overrides both clients; defaults to `API_URL_PRO` for spot and `API_URL_V2_PRO` for futures when unset).
  When `.env` is absent or a key is empty, tests fall back to the previous placeholder values. Added `.env.example` template and ignored `.env` in `.gitignore`.


### v1.4.0 Release
#### New Features
- New
  - `/contract/private/modify-limit-order` Modify Limit Orders(SIGNED)
  - `/contract/private/cancel-all-after` Timed Cancel All Orders (SIGNED)
  - `/contract/private/set-position-mode` Set Position Mode (SIGNED)
  - `/contract/private/get-position-mode` Get Position Mode (KEYED)
  - `/contract/private/position-v2` Get Current Position V2 (KEYED)
  - `/contract/public/leverage-bracket` Get Current Leverage Risk Limit
  - `/contract/public/market-trade` Query the latest trade data
  - `/account/v1/withdraw/address/list` Query Withdraw Address List (KEYED)
- Update
  - `/contract/private/submit-order` Submit Order(SIGNED): Add new request field **stp_mode**
  - `/contract/private/order` Get Order Detail (KEYED): Add new request field **account**
  - `/contract/private/order-history` Get Order History (KEYED): Add new request field **account**, **order_id**, **client_order_id**
  - `/contract/private/position` Get Current Position (KEYED): Add new request field **account**
  - `/contract/private/position-risk` Get Current Position Risk Details(KEYED): Add new request field **account**
  - `/contract/private/trades` Get Order Trade (KEYED): Add new request field **account**
  - `/contract/private/transaction-history` Get Transaction History (KEYED): Add new request field **account**
  - `/contract/private/trades` Get Order Trade: Request field **symbol** changed to optional
  - `/account/v1/currencies` Get Currencies: Add new request field **currencies**
  - `/account/v2/deposit-withdraw/history` Get Deposit And Withdraw History (KEYED): Add new request field **startTime** and **endTime**
  - `/spot/v2/submit_order` New Order(v2) (SIGNED): Add new request field **stpMode**
  - `/spot/v4/batch_orders` New Batch Order(v4) (SIGNED): Add new request field **stpMode**


### v1.3.0 Release
#### New Features
- New
  - `/contract/private/submit-trail-order` Submit Trail Order (SIGNED)
  - `/contract/private/cancel-trail-order` Cancel Trail Order (SIGNED)
  - `/contract/public/funding-rate-history` Query Funding Rate History
  - `/contract/public/transaction-history` Query Transaction History (KEYED)
  - `/contract/public/markprice-kline` Get MarkPrice K-line
- Update
  - `/contract/private/submit-order` Submit Order (SIGNED): Remove the Request Parameters related replacing trail orders
  - `/contract/private/modify-plan-order` Modify Plan Order (SIGNED): Remove the Request Parameters **client_order_id**

---

### v1.2.2 Release
#### Bug Fixes
- Remove the space in the `examples/spot/margin_loan /` path to solve the problem that windows cannot be pulled

---

### v1.2.1 Release
#### Improvements
- The domain name `wss://openapi-ws.bitmart.com` will not provide Futures 1.0 Websocket services.
  Please use the domain name `wss://openapi-ws-v2.bitmart.com` to access Futures 2.0 Websocket services
- Change the value of the variable FUTURES_WS_URL
  from `wss://openapi-ws.bitmart.com/api?protocol=1.1` to `wss://openapi-ws-v2.bitmart.com/api?protocol=1.1`
- Change the value of the variable FUTURES_WS_USER
  from `wss://openapi-ws.bitmart.com/user?protocol=1.1` to `wss://openapi-ws-v2.bitmart.com/user?protocol=1.1`


---

### v1.2.0 Release
#### New Features
- New
  - `/contract/private/trade-fee-rate` Support querying trade fee rate(KEYED)
#### Improvements
- Add constant API_URL_V2_PRO=`https://api-cloud-v2.bitmart.com`
- The ping/pong mechanism of the spot websocket has been modified to support `ping` text

---

### v1.1.0 Release
#### New Features
- New
  - `/contract/private/submit-tp-sl-order`
  - `/contract/private/modify-plan-order`
  - `/contract/private/modify-preset-plan-order`
  - `/contract/private/modify-tp-sl-order`
- Updated
  - `/contract/private/cancel-order` Add new request field **client_order_id**
  - `/contract/private/cancel-plan-order` Add new request field **client_order_id**
  - `/contract/private/current-plan-order` Add new request field **plan_type**

---

### v1.0.2 Release
#### New Features
- New
  - `/spot/v4/batch_orders`
  - `/spot/v4/cancel_orders`
  - `/spot/v4/cancel_all`
  - `/contract/private/current-plan-order`
  - `/contract/private/position-risk`
- Updated
  - `/spot/quotation/v3/lite-klines`
  - `/spot/quotation/v3/klines`
  - `/spot/quotation/v3/books`
  - `/account/v1/wallet`
  - `/account/v1/withdraw/apply`
  - `/account/v2/deposit-withdraw/history"`
  - `/spot/v3/cancel_order`
  - `/contract/private/submit-order"`
  - `/contract/private/submit-plan-order`
- Removed
  - `/spot/v2/ticker`
  - `/spot/v1/ticker_detail`
  - `/spot/v1/steps`
  - `/spot/v1/symbols/kline`
  - `/spot/v1/symbols/book`
  - `/spot/v1/symbols/trades"`
  - `/spot/v2/batch_orders`
  - `/spot/v1/cancel_orders`
#### Improvements
- Support custom request headers
- Support custom logging
#### Bug Fixes
- The fields of the `CloudResponse` are now publicly accessible
- The fields of the `RateLimit` are now publicly accessible

---

### v1.0.1 Release
#### New Features
##### 2023-09-08
- New endpoints for API Futures Trading
  - <code>/contract/private/get-open-orders</code>Get All Open Orders (KEYED)
  - <code>/contract/private/submit-leverage</code>Submit Leverage (SIGNED)
- New endpoints for API Spot Market
  - <code>/spot/quotation/v3/tickers</code> Get Ticker of All Pairs (V3)
    <code>/spot/quotation/v3/ticker</code> Get Ticker of a Trading Pair(V3)
    <code>/spot/quotation/v3/lite-klines</code> Get Latest K-Line (V3)
    <code>/spot/quotation/v3/klines</code> Get History K-Line (V3)
    <code>/spot/quotation/v3/books</code> Get Depth(V3)
    <code>/spot/quotation/v3/trades</code> Get Recent Trades(V3)

---

### v1.0.0 Release
#### New Features
##### 2023-06-09
- New endpoints for API Futures Trading
    - <code>/contract/private/submit-plan-order</code>Applicable for placing contract plan orders
    - <code>/contract/private/cancel-plan-order</code>Applicable for canceling a specific contract plan order
    - <code>/account/v1/transfer-contract</code>Transfer between spot account and contract account
    - <code>/account/v1/transfer-contract-list</code>Query futures account transfer records
- New endpoints for Spot / Margin trading
    - <code>/spot/v4/query/order</code>Query order by id (v4)
    - <code>/spot/v4/query/client-order</code>Query order by client order id (v4)
    - <code>/spot/v4/query/open-orders</code>Current open orders (v4)
    - <code>/spot/v4/query/history-orders</code>Account orders (v4)
    - <code>/spot/v4/query/trades Account</code>trade list (v4)
    - <code>/spot/v4/query/order-trades</code>Order trade list(v4)
- Remove endpoints for Spot / Margin trading
  - <code>/spot/v2/order_detail</code>
  - <code>/spot/v3/orders</code>
  - <code>/spot/v2/trades</code>
  - <code>/contract/v1/tickers</code>

##### 2022-11-8
- New endpoints for Contract Market
    - <code>/contract/public/details</code>Get contract details
    - <code>/contract/public/depth</code>Get contract depth
    - <code>/contract/public/open-interest</code>Get contract open interest
    - <code>/contract/public/funding-rate</code>Get contract funding rate
    - <code>/contract/public/kline</code>Get contract kline
- New endpoints for Contract Account
    - <code>/contract/private/assets-detail</code>Get contract user assets detail
- New endpoints for Contract Trade
    - <code>/contract/private/order</code>Get contract order detail
    - <code>/contract/private/order-history</code>Get contract order history
    - <code>/contract/private/position</code>Get contract position
    - <code>/contract/private/trades</code>Get contract trades
    - <code>/contract/private/submit_order</code>Post contract submit order
    - <code>/contract/private/cancel_order</code>Post contract cancel order
    - <code>/contract/private/cancel_orders</code>Post contract batch cancel orders
- New endpoints for Contract WebSocket
    - contract websocket public channel address<code>wss://openapi-ws.bitmart.com/api?protocol=1.1</code>
    - contract websocket private channel address<code>wss://openapi-ws.bitmart.com/user?protocol=1.1</code>

##### 2022-11-03
- New endpoints for API Broker
    - <code>/spot/v1/broker/rebate</code>Applicable to query API Broker's rebate records
- Update endpoints for Spot / Margin trading
    - <code>/spot/v3/orders</code> <code>/spot/v2/trades</code>add start_time and end_time field for flexible querying
    - add new order status 11 = Partially filled and canceled

##### 2022-10-20
- Upgrade endpoints for Spot
    - <code>/spot/v1/ticker</code> has been upgraded to <code>/spot/v2/ticker</code> and <code>/spot/v1/ticker_detail</code>
    - <code>/spot/v1/submit_order</code> has been upgraded to <code>/spot/v2/submit_order</code>
    - <code>/spot/v1/batch_orders</code> has been upgraded to <code>/spot/v2/batch_orders</code>
    - <code>/spot/v2/cancel_order</code> has been upgraded to <code>/spot/v3/cancel_order</code>
    - <code>/spot/v1/order_detail</code> has been upgraded to <code>/spot/v2/order_detail</code>
    - <code>/spot/v2/orders</code> has been upgraded to <code>/spot/v3/orders</code>
    - <code>/spot/v1/trades</code> has been upgraded to <code>/spot/v2/trades</code>
- New endpoints for Spot & Margin
    - <code>/spot/v1/margin/isolated/account</code>Applicable for isolated margin account inquiries
    - <code>/spot/v1/margin/isolated/transfer</code>For fund transfers between a margin account and spot account
    - <code>/spot/v1/user_fee</code>For querying the base rate of the current user
    - <code>/spot/v1/trade_fee</code>For the actual fee rate of the trading pairs
    - <code>/spot/v1/margin/submit_order</code>Applicable for margin order placement
    - <code>/spot/v1/margin/isolated/borrow</code>Applicable to isolated margin account borrowing operations
    - <code>/spot/v1/margin/isolated/repay</code>Applicable to isolated margin account repayment operations
    - <code>/spot/v1/margin/isolated/borrow_record</code>Applicable to the inquiry of borrowing records of an isolated margin account
    - <code>/spot/v1/margin/isolated/repay_record</code>Applicable to the inquiry of repayment records of isolated margin account
    - <code>/spot/v1/margin/isolated/pairs</code>Applicable for checking the borrowing rate and borrowing amount of trading pairs

##### 2022-01-20
- Update endpoints for Spot
    - <code>/spot/v1/symbols/details</code>Add a new respond parameter trade_status, to show the trading status of a trading pair symbol.

##### 2022-01-18
- websocket public channel address<code>wss://ws-manager-compress.bitmart.com?protocol=1.1</code>will be taken down on 2022-02-28 UTC time,The new address is<code>wss://ws-manager-compress.bitmart.com/api?protocol=1.1</code>

##### 2021-11-24
- New endpoints for Spot
    - <code>/spot/v2/orders</code>Get User Order History V2
    - <code>/spot/v1/batch_orders</code>Batch Order
- Update endpoints for Spot
    - <code>/spot/v1/symbols/kline</code>Add new field 'quote_volume'
    - <code>/spot/v1/symbols/trades</code>Add optional parameter N to return the number of items, the default is up to 50 items
    - <code>/spot/v1/order_detail</code>Add new field 'unfilled_volume'
    - <code>/spot/v1/submit_order</code>The request parameter type added limit_maker and ioc order types
- New endpoints for Account
    - <code>/account/v2/deposit-withdraw/history</code>Get Deposit And Withdraw  History V2
- Update endpoints for Account
    - <code>/account/v1/wallet</code>Remove the account_type,Only respond to currency accounts; you can bring currency parameters (optional)

##### 2021-11-06
- Update endpoints for Spot WebSocket
    - Public-Depth Channel:
        - spot/depth50     50 Level Depth Channel
        - spot/depth100    100 Level Depth Channel
    - User-Trade Channel:
        - Eligible pushes add new orders successfully

##### 2021-01-19
- New endpoints for Spot WebSocket
    - Public - ticket channels
    - Public - K channel
    - Public - trading channels
    - Public - depth channels
    - Login
    - User - Trading Channel

##### 2020-07-16
- Interface Spot API `Cancel Order` update to v2 version that is `POST https://api-cloud.bitmart.com/spot/v2/cancel_order`
- UserAgent set "BitMart-GO-SDK/1.0.1"

##### 2020-09-21
- Interface Spot API `/spot/v1/symbols/book` add `size` parameter, which represents the number of depths
