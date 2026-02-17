# Location-Based Attendance System

A simple web application for attendance tracking using Geolocation, built with Golang (Gin) and MongoDB.

## Features
- **Authentication**: JWT-based auth (Employee & Admin).
- **Geolocation Attendance**: Validate user location within a specific radius.
- **Role-based Access**: Admin can approve users and view logs.
- **Dashboards**: Separate dashboards for Employees and Admins.

## Prerequisites
- Go 1.20+
- MongoDB (running on localhost:27017 or update .env)

## Setup & Run

1.  **Clone/Download** the repository.
2.  **Install Dependencies**:
    ```bash
    go mod tidy
    ```
3.  **Configuration**:
    - Update `.env` file if needed (MongoDB URI, Office Location).
    - default office location is set to a dummy value (Monas, Jakarta). Update `OFFICE_LAT` and `OFFICE_LONG` to your testing location.

4.  **Run the Application**:
    ```bash
    go run main.go
    ```

5.  **Access the App**:
    - Open `http://localhost:8080` in your browser.

## Default Admin Credentials
- **Email**: `admin@company.com`
- **Password**: `admin123`
*(Created automatically on first run)*

## Application Flow
1.  **Register** a new user (Status: Pending).
2.  **Login** as Admin (`admin@company.com`).
3.  **Approve** the new user in the Admin Dashboard.
4.  **Login** as the new User.
5.  **Click "Absen Masuk"** (Must be within 200m of office location defined in .env).
