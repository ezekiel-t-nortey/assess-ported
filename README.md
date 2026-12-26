# Assess â€“ School Assessment Management System

Assess is a desktop-based school assessment management system designed to help schools manage student information, academic results, and School-Based Assessment (SBA).

Built with Go, React, TypeScript, and SQLite, Assess combines a modern desktop interface with local data storage and Google Sheets integration.

## Overview

Assess provides schools with a centralized application for managing academic information and assessment activities.

The application is designed to simplify academic record management while supporting data synchronization with Google Sheets.


## Download

The latest Windows release of Assess is available below.

**[Download Assess v1.0.0](https://github.com/ezekiel-t-nortey/assess-ported/releases/tag/v1.0.0)**

Platform: Windows 64-bit.



## Application Preview

### Landing Page

![Assess Landing Page](docs/screenshots/landing-page.png)

### Login Page

![Assess Login Page](docs/screenshots/login.png)

## Features

- **Student Management:** Register, organize, and manage student records.
- **Results Management:** Manage students' academic results and generate term-based reports.
- **School-Based Assessment:** Manage SBA records and assessment results.
- **Academic Reporting:** View and generate academic performance reports.
- **Local Database:** Store application data locally using SQLite.
- **Google Sheets Integration:** Connect and synchronize school data with Google Sheets.
- **Desktop Application:** A cross-platform desktop application powered by Wails.

## Technology Stack

| Area | Technologies |
|---|---|
| Backend | Go |
| Frontend | React, TypeScript |
| Desktop Framework | Wails |
| Database | SQLite |
| Styling | Tailwind CSS |
| Data Integration | Google Sheets API |

## Project Structure

```text
AssessPorted/
â”œâ”€â”€ api/
â”œâ”€â”€ frontend/
â”œâ”€â”€ internal/
â”œâ”€â”€ app.go
â”œâ”€â”€ main.go
â”œâ”€â”€ go.mod
â”œâ”€â”€ go.sum
â”œâ”€â”€ package.json
â”œâ”€â”€ package-lock.json
â””â”€â”€ wails.json
```

## Development Setup

### Prerequisites

- Go
- Node.js and npm
- Wails CLI

### Installation

Clone the repository:

```bash
git clone https://github.com/ezekiel-t-nortey/assess-ported.git
```

Navigate into the project:

```bash
cd assess-ported
```

Install frontend dependencies:

```bash
npm install
```

Start the development server:

```bash
wails dev
```

### Production Build

To build the desktop application:

```bash
wails build
```

## Project Status

Assess is a completed software project developed to support school assessment and academic record management.

## Author

**Ezekiel Nortey**

- GitHub: [ezekiel-t-nortey](https://github.com/ezekiel-t-nortey)
- Email: ezekieltnortey@gmail.com

---

Developed with a focus on practical software solutions for education.
