# 🚀 User Management System

A modern, elegant user management application built with React, TypeScript, and Material-UI featuring beautiful claymorphism design.

## ✨ Features

- **Modern UI/UX**: Beautiful claymorphism design with smooth animations
- **User Management**: Add, view, search, and delete users
- **Real-time Search**: Instant filtering of users by name
- **Responsive Design**: Works perfectly on all devices
- **TypeScript**: Full type safety and better development experience
- **React Query**: Efficient data fetching and caching
- **Material-UI**: Professional component library with custom theming

## 🎨 Design Features

- **Claymorphism Style**: Modern 3D effects with soft shadows
- **Gradient Backgrounds**: Beautiful color transitions
- **Glass Effects**: Backdrop filters and transparency
- **Smooth Animations**: Hover effects and transitions
- **Custom Theme**: Tailored Material-UI theme with claymorphism

## 🛠️ Tech Stack

### Frontend
- **React 18** - Modern React with hooks
- **TypeScript** - Type-safe JavaScript
- **Material-UI (MUI)** - Component library
- **React Query** - Data fetching and state management
- **Axios** - HTTP client

### Styling
- **Emotion** - CSS-in-JS styling
- **Custom Theme** - Claymorphism design system
- **Responsive Design** - Mobile-first approach

## 🚀 Getting Started

### Prerequisites
- Node.js (v16 or higher)
- npm or yarn

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/sultonsabillar/user-management-system.git
   cd user-management-system/FE
   ```

2. **Install dependencies**
   ```bash
   npm install
   ```

3. **Start development server**
   ```bash
   npm start
   ```

4. **Open your browser**
   Navigate to `http://localhost:3000`

## 📁 Project Structure

```
FE/
├── src/
│   ├── components/
│   │   ├── AddUserForm.tsx      # User creation form
│   │   ├── UserManagement.tsx   # Main management component
│   │   └── UserTable.tsx        # Users table display
│   ├── services/
│   │   └── api.ts              # API service layer
│   ├── types/
│   │   └── index.ts            # TypeScript type definitions
│   ├── App.tsx                 # Main app component
│   └── index.tsx               # App entry point
├── public/
└── package.json
```

## 🔧 Available Scripts

- `npm start` - Start development server
- `npm build` - Build for production
- `npm test` - Run tests
- `npm run type-check` - TypeScript type checking

## 🎯 API Integration

The application integrates with [JSONPlaceholder API](https://jsonplaceholder.typicode.com/) for demonstration purposes:

- **GET** `/users` - Fetch all users
- **POST** `/users` - Create new user
- **PUT** `/users/:id` - Update user
- **DELETE** `/users/:id` - Delete user

## 🎨 Customization

### Theme Colors
- **Primary**: Indigo (`#6366f1`)
- **Secondary**: Pink (`#ec4899`)
- **Success**: Emerald (`#10b981`)
- **Error**: Red (`#ef4444`)

### Styling
All styling is centralized in `App.tsx` theme configuration. You can easily modify:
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

### Build for Production
```bash
npm run build
```

### Deploy to Netlify
1. Build the project
2. Drag and drop the `build` folder to Netlify
3. Configure custom domain if needed

### Deploy to Vercel
1. Connect your GitHub repository to Vercel
2. Vercel will automatically deploy on push
3. Configure environment variables if needed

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
- [JSONPlaceholder](https://jsonplaceholder.typicode.com/) for the demo API
- Claymorphism design inspiration from modern UI trends

## 📞 Support

If you have any questions or need help, feel free to:
- Open an issue on GitHub
- Contact me at sultonsabillar@gmail.com
- Check the documentation

---

⭐ **Star this repository if you found it helpful!**
