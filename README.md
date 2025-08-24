# 🚀 User Management System

A full-stack user management application built with modern technologies featuring beautiful claymorphism design on the frontend and robust backend API.

## ✨ Features

- **Modern UI/UX**: Beautiful claymorphism design with smooth animations
- **Full-Stack Application**: Complete frontend and backend implementation
- **User Management**: Add, view, search, update, and delete users
- **Real-time Search**: Instant filtering of users by name
- **Responsive Design**: Works perfectly on all devices
- **TypeScript**: Full type safety across frontend and backend
- **React Query**: Efficient data fetching and caching
- **Material-UI**: Professional component library with custom theming

## 🎨 Design Features

- **Claymorphism Style**: Modern 3D effects with soft shadows
- **Gradient Backgrounds**: Beautiful color transitions
- **Glass Effects**: Backdrop filters and transparency
- **Smooth Animations**: Hover effects and transitions
- **Custom Theme**: Tailored Material-UI theme with claymorphism

## 🛠️ Tech Stack

### Frontend (FE/)
- **React 18** - Modern React with hooks
- **TypeScript** - Type-safe JavaScript
- **Material-UI (MUI)** - Component library
- **React Query** - Data fetching and state management
- **Axios** - HTTP client

### Backend (BE/)
- **Node.js** - JavaScript runtime
- **Express.js** - Web application framework
- **TypeScript** - Type-safe JavaScript
- **Prisma** - Database ORM
- **PostgreSQL** - Relational database
- **JWT** - Authentication
- **Bcrypt** - Password hashing

### Styling
- **Emotion** - CSS-in-JS styling
- **Custom Theme** - Claymorphism design system
- **Responsive Design** - Mobile-first approach

## 🚀 Getting Started

### Prerequisites
- Node.js (v16 or higher)
- npm or yarn
- PostgreSQL database
- Git

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/sultonsabillar/user-management-system.git
   cd user-management-system
   ```

2. **Install Frontend Dependencies**
   ```bash
   cd FE
   npm install
   ```

3. **Install Backend Dependencies**
   ```bash
   cd ../BE
   npm install
   ```

4. **Setup Database**
   ```bash
   # Create PostgreSQL database
   createdb user_management_db
   
   # Run database migrations
   npx prisma migrate dev
   ```

5. **Configure Environment Variables**
   ```bash
   # Copy .env.example to .env
   cp .env.example .env
   
   # Edit .env with your database credentials
   DATABASE_URL="postgresql://username:password@localhost:5432/user_management_db"
   JWT_SECRET="your-secret-key"
   PORT=5000
   ```

6. **Start Backend Server**
   ```bash
   cd BE
   npm run dev
   ```

7. **Start Frontend Development Server**
   ```bash
   cd FE
   npm start
   ```

8. **Open your browser**
   - Frontend: `http://localhost:3000`
   - Backend API: `http://localhost:5000`

## 📁 Project Structure

```
user-management-system/
├── FE/                          # Frontend Application
│   ├── src/
│   │   ├── components/
│   │   │   ├── AddUserForm.tsx      # User creation form
│   │   │   ├── UserManagement.tsx   # Main management component
│   │   │   └── UserTable.tsx        # Users table display
│   │   ├── services/
│   │   │   └── api.ts              # API service layer
│   │   ├── types/
│   │   │   └── index.ts            # TypeScript type definitions
│   │   ├── App.tsx                 # Main app component
│   │   └── index.tsx               # App entry point
│   ├── public/
│   ├── package.json
│   ├── tsconfig.json
│   └── README.md
├── BE/                          # Backend API
│   ├── src/
│   │   ├── controllers/           # Route controllers
│   │   ├── middleware/            # Custom middleware
│   │   ├── models/                # Data models
│   │   ├── routes/                # API routes
│   │   ├── services/              # Business logic
│   │   ├── utils/                 # Utility functions
│   │   ├── app.ts                 # Express app setup
│   │   └── server.ts              # Server entry point
│   ├── prisma/                    # Database schema and migrations
│   ├── package.json
│   ├── tsconfig.json
│   └── README.md
├── README.md                      # This file
├── LICENSE                        # MIT License
└── .gitignore                     # Git ignore patterns
```

## 🔧 Available Scripts

### Frontend (FE/)
- `npm start` - Start development server
- `npm build` - Build for production
- `npm test` - Run tests
- `npm run type-check` - TypeScript type checking

### Backend (BE/)
- `npm run dev` - Start development server with nodemon
- `npm start` - Start production server
- `npm run build` - Build TypeScript to JavaScript
- `npm run migrate` - Run database migrations
- `npm run seed` - Seed database with sample data

## 🎯 API Endpoints

### Authentication
- **POST** `/api/auth/register` - User registration
- **POST** `/api/auth/login` - User login
- **POST** `/api/auth/logout` - User logout

### Users
- **GET** `/api/users` - Fetch all users
- **GET** `/api/users/:id` - Fetch user by ID
- **POST** `/api/users` - Create new user
- **PUT** `/api/users/:id` - Update user
- **DELETE** `/api/users/:id` - Delete user

### Search & Filter
- **GET** `/api/users/search?q=query` - Search users by name or email
- **GET** `/api/users?page=1&limit=10` - Paginated users

## 🎨 Customization

### Theme Colors
- **Primary**: Indigo (`#6366f1`)
- **Secondary**: Pink (`#ec4899`)
- **Success**: Emerald (`#10b981`)
- **Error**: Red (`#ef4444`)

### Styling
All styling is centralized in `FE/src/App.tsx` theme configuration. You can easily modify:
- Color palette
- Border radius
- Shadows and effects
- Typography
- Component styling

## 📱 Responsive Design

- **Mobile First**: Optimized for mobile devices
- **Breakpoints**: Responsive grid system
- **Touch Friendly**: Optimized for touch interactions
- **Cross Browser**: Works on all modern browsers

## 🚀 Deployment

### Frontend Deployment
```bash
cd FE
npm run build
```

### Backend Deployment
```bash
cd BE
npm run build
npm start
```

### Deploy to Netlify (Frontend)
1. Build the frontend project
2. Drag and drop the `FE/build` folder to Netlify
3. Configure custom domain if needed

### Deploy to Vercel (Frontend)
1. Connect your GitHub repository to Vercel
2. Set build command: `cd FE && npm install && npm run build`
3. Set output directory: `FE/build`

### Deploy to Railway/Heroku (Backend)
1. Connect your GitHub repository
2. Set environment variables
3. Deploy automatically on push

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 👨‍💻 Author

**Sulton Sabilla Rosad**
- GitHub: [@sultonsabillar](https://github.com/sultonsabillar)
- Email: sultonsabillar@gmail.com

## 🙏 Acknowledgments

- [Material-UI](https://mui.com/) for the component library
- [React Query](https://tanstack.com/query) for data management
- [Express.js](https://expressjs.com/) for the backend framework
- [Prisma](https://www.prisma.io/) for database management
- Claymorphism design inspiration from modern UI trends

## 📞 Support

If you have any questions or need help, feel free to:
- Open an issue on GitHub
- Contact me at sultonsabillar@gmail.com
- Check the documentation

---

⭐ **Star this repository if you found it helpful!**
