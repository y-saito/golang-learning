# Protocol Documentation
<a name="top"></a>

## Table of Contents

- [learning/v1/learning.proto](#learning_v1_learning-proto)
    - [CreateOrderRequest](#learning-v1-CreateOrderRequest)
    - [CreateProductRequest](#learning-v1-CreateProductRequest)
    - [CreateUserRequest](#learning-v1-CreateUserRequest)
    - [GetOrderRequest](#learning-v1-GetOrderRequest)
    - [GetProductRequest](#learning-v1-GetProductRequest)
    - [GetUserRequest](#learning-v1-GetUserRequest)
    - [Order](#learning-v1-Order)
    - [Product](#learning-v1-Product)
    - [User](#learning-v1-User)
  
    - [OrderService](#learning-v1-OrderService)
    - [ProductService](#learning-v1-ProductService)
    - [UserService](#learning-v1-UserService)
  
- [Scalar Value Types](#scalar-value-types)



<a name="learning_v1_learning-proto"></a>
<p align="right"><a href="#top">Top</a></p>

## learning/v1/learning.proto



<a name="learning-v1-CreateOrderRequest"></a>

### CreateOrderRequest
CreateOrderRequest defines the payload to create an order.


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  | Required. Order id. |
| user_id | [string](#string) |  | Required. User id. |
| amount_jpy | [int64](#int64) |  | Required. Amount in JPY (&gt; 0). |






<a name="learning-v1-CreateProductRequest"></a>

### CreateProductRequest
CreateProductRequest defines the payload to create a product.


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  | Required. Product id. |
| name | [string](#string) |  | Required. Product name. |
| price_jpy | [int64](#int64) |  | Required. Price in JPY (&gt; 0). |






<a name="learning-v1-CreateUserRequest"></a>

### CreateUserRequest
CreateUserRequest defines the payload to create a user.


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  | Required. User id. |
| name | [string](#string) |  | Required. User display name. |






<a name="learning-v1-GetOrderRequest"></a>

### GetOrderRequest
GetOrderRequest defines the query key to fetch one order.


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  | Required. Order id. |






<a name="learning-v1-GetProductRequest"></a>

### GetProductRequest
GetProductRequest defines the query key to fetch one product.


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  | Required. Product id. |






<a name="learning-v1-GetUserRequest"></a>

### GetUserRequest
GetUserRequest defines the query key to fetch one user.


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  | Required. User id. |






<a name="learning-v1-Order"></a>

### Order
Order is the canonical order DTO for inter-service communication.


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  | Business unique identifier. Example: &#34;o-1&#34; |
| user_id | [string](#string) |  | User identifier who owns this order. Example: &#34;u-1&#34; |
| amount_jpy | [int64](#int64) |  | Order amount in JPY. Must be positive. Example: 3200 |
| created_at | [google.protobuf.Timestamp](#google-protobuf-Timestamp) |  | Server-side creation time in UTC. |






<a name="learning-v1-Product"></a>

### Product
Product is the canonical product DTO for inter-service communication.


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  | Business unique identifier. Example: &#34;p-1&#34; |
| name | [string](#string) |  | Product display name. Example: &#34;Apple&#34; |
| price_jpy | [int64](#int64) |  | Product price in JPY. Must be positive. Example: 120 |






<a name="learning-v1-User"></a>

### User
User is the canonical user DTO for inter-service communication.


| Field | Type | Label | Description |
| ----- | ---- | ----- | ----------- |
| id | [string](#string) |  | Business unique identifier. Example: &#34;u-1&#34; |
| name | [string](#string) |  | Display name. Example: &#34;Taro&#34; |





 

 

 


<a name="learning-v1-OrderService"></a>

### OrderService
OrderService は受注情報の登録/参照を提供します。

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| CreateOrder | [CreateOrderRequest](#learning-v1-CreateOrderRequest) | [Order](#learning-v1-Order) | CreateOrder registers a new order. 想定エラー: - INVALID_ARGUMENT: フィールド不正（例: amount_jpy &lt;= 0） |
| GetOrder | [GetOrderRequest](#learning-v1-GetOrderRequest) | [Order](#learning-v1-Order) | GetOrder returns one order by unique id. 想定エラー: - INVALID_ARGUMENT: id が空 - NOT_FOUND: 対象受注が存在しない |


<a name="learning-v1-ProductService"></a>

### ProductService
ProductService は商品情報の登録/参照を提供します。

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| CreateProduct | [CreateProductRequest](#learning-v1-CreateProductRequest) | [Product](#learning-v1-Product) | CreateProduct registers a new product. 想定エラー: - INVALID_ARGUMENT: フィールド不正（例: price_jpy &lt;= 0） |
| GetProduct | [GetProductRequest](#learning-v1-GetProductRequest) | [Product](#learning-v1-Product) | GetProduct returns one product by unique id. 想定エラー: - INVALID_ARGUMENT: id が空 - NOT_FOUND: 対象商品が存在しない |


<a name="learning-v1-UserService"></a>

### UserService
UserService はユーザー情報の登録/参照を提供します。

| Method Name | Request Type | Response Type | Description |
| ----------- | ------------ | ------------- | ------------|
| CreateUser | [CreateUserRequest](#learning-v1-CreateUserRequest) | [User](#learning-v1-User) | CreateUser registers a new user. 想定エラー: - INVALID_ARGUMENT: id/name が空、またはドメインルール違反 |
| GetUser | [GetUserRequest](#learning-v1-GetUserRequest) | [User](#learning-v1-User) | GetUser returns one user by unique id. 想定エラー: - INVALID_ARGUMENT: id が空 - NOT_FOUND: 対象ユーザーが存在しない |

 



## Scalar Value Types

| .proto Type | Notes | C++ | Java | Python | Go | C# | PHP | Ruby |
| ----------- | ----- | --- | ---- | ------ | -- | -- | --- | ---- |
| <a name="double" /> double |  | double | double | float | float64 | double | float | Float |
| <a name="float" /> float |  | float | float | float | float32 | float | float | Float |
| <a name="int32" /> int32 | Uses variable-length encoding. Inefficient for encoding negative numbers – if your field is likely to have negative values, use sint32 instead. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="int64" /> int64 | Uses variable-length encoding. Inefficient for encoding negative numbers – if your field is likely to have negative values, use sint64 instead. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="uint32" /> uint32 | Uses variable-length encoding. | uint32 | int | int/long | uint32 | uint | integer | Bignum or Fixnum (as required) |
| <a name="uint64" /> uint64 | Uses variable-length encoding. | uint64 | long | int/long | uint64 | ulong | integer/string | Bignum or Fixnum (as required) |
| <a name="sint32" /> sint32 | Uses variable-length encoding. Signed int value. These more efficiently encode negative numbers than regular int32s. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="sint64" /> sint64 | Uses variable-length encoding. Signed int value. These more efficiently encode negative numbers than regular int64s. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="fixed32" /> fixed32 | Always four bytes. More efficient than uint32 if values are often greater than 2^28. | uint32 | int | int | uint32 | uint | integer | Bignum or Fixnum (as required) |
| <a name="fixed64" /> fixed64 | Always eight bytes. More efficient than uint64 if values are often greater than 2^56. | uint64 | long | int/long | uint64 | ulong | integer/string | Bignum |
| <a name="sfixed32" /> sfixed32 | Always four bytes. | int32 | int | int | int32 | int | integer | Bignum or Fixnum (as required) |
| <a name="sfixed64" /> sfixed64 | Always eight bytes. | int64 | long | int/long | int64 | long | integer/string | Bignum |
| <a name="bool" /> bool |  | bool | boolean | boolean | bool | bool | boolean | TrueClass/FalseClass |
| <a name="string" /> string | A string must always contain UTF-8 encoded or 7-bit ASCII text. | string | String | str/unicode | string | string | string | String (UTF-8) |
| <a name="bytes" /> bytes | May contain any arbitrary sequence of bytes. | string | ByteString | str | []byte | ByteString | string | String (ASCII-8BIT) |

