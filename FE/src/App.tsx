import React from 'react';
import { ThemeProvider, createTheme, CssBaseline } from '@mui/material';
import UserManagement from './components/UserManagement';

// Custom Claymorphism Theme
const claymorphismTheme = createTheme({
  palette: {
    mode: 'light',
    primary: {
      main: '#6366f1', // Indigo
      light: '#818cf8',
      dark: '#4f46e5',
    },
    secondary: {
      main: '#ec4899', // Pink
      light: '#f472b6',
      dark: '#db2777',
    },
    background: {
      default: '#f8fafc', // Light gray-blue
      paper: '#ffffff',
    },
    text: {
      primary: '#1e293b',
      secondary: '#64748b',
    },
    success: {
      main: '#10b981', // Emerald
    },
    error: {
      main: '#ef4444', // Red
    },
    warning: {
      main: '#f59e0b', // Amber
    },
    info: {
      main: '#3b82f6', // Blue
    },
  },
  typography: {
    fontFamily: '"Inter", "Roboto", "Helvetica", "Arial", sans-serif',
    h1: {
      fontWeight: 700,
      fontSize: '2.5rem',
      background: 'linear-gradient(135deg, #6366f1 0%, #ec4899 100%)',
      backgroundClip: 'text',
      WebkitBackgroundClip: 'text',
      WebkitTextFillColor: 'transparent',
    },
    h3: {
      fontWeight: 600,
      fontSize: '2rem',
    },
    h5: {
      fontWeight: 600,
      fontSize: '1.25rem',
    },
  },
  shape: {
    borderRadius: 16,
  },
  components: {
    MuiPaper: {
      styleOverrides: {
        root: {
          background: 'linear-gradient(135deg, #ffffff 0%, #f8fafc 100%)',
          border: '1px solid rgba(255, 255, 255, 0.8)',
          boxShadow: `
            0 8px 32px rgba(0, 0, 0, 0.1),
            0 4px 16px rgba(0, 0, 0, 0.05),
            inset 0 1px 0 rgba(255, 255, 255, 0.8)
          `,
          backdropFilter: 'blur(10px)',
          overflow: 'hidden',
        },
      },
    },
    MuiButton: {
      styleOverrides: {
        root: {
          borderRadius: 12,
          textTransform: 'none',
          fontWeight: 600,
          padding: '12px 24px',
          boxShadow: `
            0 4px 16px rgba(99, 102, 241, 0.3),
            0 2px 8px rgba(99, 102, 241, 0.2)
          `,
          '&:hover': {
            boxShadow: `
              0 6px 20px rgba(99, 102, 241, 0.4),
              0 4px 12px rgba(99, 102, 241, 0.3)
            `,
            transform: 'translateY(-2px)',
          },
          transition: 'all 0.3s cubic-bezier(0.4, 0, 0.2, 1)',
        },
        contained: {
          background: 'linear-gradient(135deg, #6366f1 0%, #818cf8 100%)',
          '&:hover': {
            background: 'linear-gradient(135deg, #4f46e5 0%, #6366f1 100%)',
          },
        },
      },
    },
    MuiTextField: {
      styleOverrides: {
        root: {
          marginBottom: '16px',
          '& .MuiOutlinedInput-root': {
            borderRadius: 8,
            background: 'rgba(255, 255, 255, 0.95)',
            backdropFilter: 'blur(10px)',
            border: '1px solid rgba(99, 102, 241, 0.15)',
            transition: 'all 0.3s ease',
            minHeight: '48px',
            '&:hover': {
              border: '1px solid rgba(99, 102, 241, 0.3)',
              background: 'rgba(255, 255, 255, 1)',
            },
            '&.Mui-focused': {
              border: '2px solid #6366f1',
              boxShadow: '0 0 0 4px rgba(99, 102, 241, 0.1)',
              background: 'rgba(255, 255, 255, 1)',
            },
            '& .MuiOutlinedInput-notchedOutline': {
              border: 'none',
            },
          },
          '& .MuiInputLabel-root': {
            color: '#64748b',
            fontSize: '0.875rem',
            transform: 'translate(16px, 16px) scale(1)',
            '&.Mui-focused': {
              color: '#6366f1',
              fontWeight: 600,
              transform: 'translate(16px, -8px) scale(0.75)',
            },
            '&.MuiFormLabel-filled': {
              color: '#6366f1',
              transform: 'translate(16px, -8px) scale(0.75)',
            },
            '&.MuiInputLabel-shrink': {
              transform: 'translate(16px, -8px) scale(0.75)',
            },
          },
          '& .MuiInputBase-input': {
            padding: '14px 16px',
            fontSize: '0.875rem',
            color: '#1e293b',
            '&::placeholder': {
              color: '#94a3b8',
              opacity: 1,
            },
          },
          '& .MuiFormHelperText-root': {
            marginLeft: '4px',
            fontSize: '0.75rem',
            color: '#ef4444',
            marginTop: '4px',
          },
        },
      },
    },
    MuiTableContainer: {
      styleOverrides: {
        root: {
          borderRadius: 16,
          overflow: 'hidden',
          background: 'linear-gradient(135deg, #ffffff 0%, #f8fafc 100%)',
          border: '1px solid rgba(255, 255, 255, 0.8)',
          boxShadow: `
            0 8px 32px rgba(0, 0, 0, 0.1),
            0 4px 16px rgba(0, 0, 0, 0.05),
            inset 0 1px 0 rgba(255, 255, 255, 0.8)
          `,
        },
      },
    },
    MuiTableCell: {
      styleOverrides: {
        root: {
          borderBottom: '1px solid rgba(99, 102, 241, 0.1)',
          padding: '16px',
        },
        head: {
          fontWeight: 700,
          color: '#6366f1',
          background: 'rgba(99, 102, 241, 0.05)',
        },
      },
    },
    MuiIconButton: {
      styleOverrides: {
        root: {
          borderRadius: 10,
          transition: 'all 0.3s cubic-bezier(0.4, 0, 0.2, 1)',
          '&:hover': {
            transform: 'scale(1.1)',
            boxShadow: '0 4px 12px rgba(0, 0, 0, 0.2)',
          },
        },
      },
    },
    MuiAlert: {
      styleOverrides: {
        root: {
          borderRadius: 12,
          border: '1px solid rgba(255, 255, 255, 0.8)',
          backdropFilter: 'blur(10px)',
        },
      },
    },
  },
});

function App() {
  return (
    <ThemeProvider theme={claymorphismTheme}>
      <CssBaseline />
      <div style={{ 
        minHeight: '100vh',
        background: 'linear-gradient(135deg, #f8fafc 0%, #e2e8f0 50%, #cbd5e1 100%)',
        padding: '20px 0'
      }}>
        <UserManagement />
      </div>
    </ThemeProvider>
  );
}

export default App;