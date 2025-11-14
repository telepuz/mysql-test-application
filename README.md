# MySQL Test Application

Application for testing HA MySQL

### Usage

1. Make `.env` file
    ```
    DB_HOST_RW=localhost
    DB_PORT_RW=3306
    DB_HOST_RO=localhost
    DB_PORT_RO=3306
    DB_USER=app
    DB_PASS=Qwerty123
    DB_NAME=test_db
    ```
1. Run `make run`
