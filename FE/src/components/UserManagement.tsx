import React, { useState } from 'react';
import {
  Container,
  Typography,
  Box,
  Paper,
  TextField,
  Grid,
  Alert,
  Snackbar,
  Chip,
  Divider,
} from '@mui/material';
import UserTable from './UserTable';
import AddUserForm from './AddUserForm';
import { SnackbarState } from '../types';

const UserManagement: React.FC = () => {
  const [searchTerm, setSearchTerm] = useState<string>('');
  const [snackbar, setSnackbar] = useState<SnackbarState>({
    open: false,
    message: '',
    severity: 'success',
  });

  const handleSnackbarClose = (): void => {
    setSnackbar({ ...snackbar, open: false });
  };

  const showSnackbar = (message: string, severity: 'success' | 'error' | 'warning' | 'info' = 'success'): void => {
    setSnackbar({
      open: true,
      message,
      severity,
    });
  };

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      {/* Header Section with Claymorphism */}
      <Box sx={{ 
        mb: 6, 
        textAlign: 'center',
        position: 'relative'
      }}>
        <Typography 
          variant="h1" 
          component="h1" 
          gutterBottom
          sx={{
            mb: 2,
            textShadow: '0 4px 8px rgba(0, 0, 0, 0.1)',
            position: 'relative',
            '&::after': {
              content: '""',
              position: 'absolute',
              bottom: '-10px',
              left: '50%',
              transform: 'translateX(-50%)',
              width: '80px',
              height: '4px',
              background: 'linear-gradient(135deg, #6366f1 0%, #ec4899 100%)',
              borderRadius: '2px',
              boxShadow: '0 2px 8px rgba(99, 102, 241, 0.3)',
            }
          }}
        >
          User Management System
        </Typography>
        
        <Box sx={{ 
          display: 'flex', 
          gap: 2, 
          justifyContent: 'center',
          alignItems: 'center',
          flexWrap: 'wrap'
        }}>
          <Chip 
            label="sultonsabillar@gmail.com" 
            color="primary" 
            variant="outlined"
            sx={{
              borderRadius: '20px',
              border: '2px solid rgba(99, 102, 241, 0.3)',
              background: 'rgba(99, 102, 241, 0.05)',
              backdropFilter: 'blur(10px)',
              fontWeight: 600,
            }}
          />
          <Chip 
            label="github.com/sultonsabillar" 
            color="secondary" 
            variant="outlined"
            sx={{
              borderRadius: '20px',
              border: '2px solid rgba(236, 72, 153, 0.3)',
              background: 'rgba(236, 72, 153, 0.05)',
              backdropFilter: 'blur(10px)',
              fontWeight: 600,
              cursor: 'pointer',
              '&:hover': {
                background: 'rgba(236, 72, 153, 0.1)',
                border: '2px solid rgba(236, 72, 153, 0.5)',
              },
            }}
            onClick={() => window.open('https://github.com/sultonsabillar', '_blank')}
          />
        </Box>
      </Box>
      
      {/* Add User Section */}
      <Box sx={{ mb: 5 }}>
        <Paper 
          sx={{ 
            p: 4,
            position: 'relative',
            overflow: 'visible',
            '&::before': {
              content: '""',
              position: 'absolute',
              top: 0,
              left: 0,
              right: 0,
              height: '4px',
              background: 'linear-gradient(90deg, #6366f1 0%, #ec4899 50%, #10b981 100%)',
            }
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', mb: 3 }}>
            <Box sx={{
              width: '40px',
              height: '40px',
              borderRadius: '50%',
              background: 'linear-gradient(135deg, #6366f1 0%, #818cf8 100%)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              mr: 2,
              boxShadow: '0 4px 12px rgba(99, 102, 241, 0.3)',
            }}>
              <Typography variant="h6" sx={{ color: 'white', fontWeight: 700 }}>+</Typography>
            </Box>
            <Typography variant="h5" sx={{ fontWeight: 600, color: '#1e293b' }}>
              Add New User
            </Typography>
          </Box>
          <Box sx={{ pt: 2 }}>
            <AddUserForm onSuccess={showSnackbar} />
          </Box>
        </Paper>
      </Box>

      {/* Users List Section */}
      <Box sx={{ mb: 4 }}>
        <Paper 
          sx={{ 
            p: 4,
            position: 'relative',
            overflow: 'visible',
            '&::before': {
              content: '""',
              position: 'absolute',
              top: 0,
              left: 0,
              right: 0,
              height: '4px',
              background: 'linear-gradient(90deg, #10b981 0%, #3b82f6 50%, #f59e0b 100%)',
            }
          }}
        >
          <Box sx={{ display: 'flex', alignItems: 'center', mb: 3 }}>
            <Box sx={{
              width: '40px',
              height: '40px',
              borderRadius: '50%',
              background: 'linear-gradient(135deg, #10b981 0%, #34d399 100%)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              mr: 2,
              boxShadow: '0 4px 12px rgba(16, 185, 129, 0.3)',
            }}>
              <Typography variant="h6" sx={{ color: 'white', fontWeight: 700 }}>👥</Typography>
            </Box>
            <Typography variant="h5" sx={{ fontWeight: 600, color: '#1e293b' }}>
              Users List
            </Typography>
          </Box>
          
          <Divider sx={{ mb: 3, opacity: 0.3 }} />
          
          <Grid container spacing={3} alignItems="center" sx={{ mb: 3 }}>
            <Grid item xs={12} sm={6}>
              <Box sx={{ display: 'flex', alignItems: 'center' }}>
                <Chip 
                  label={`${searchTerm ? 'Searching...' : 'All Users'}`}
                  color="secondary"
                  variant="outlined"
                  size="small"
                  sx={{ mr: 2 }}
                />
                <Typography variant="body2" color="textSecondary">
                  {searchTerm ? 'Filtered results' : 'Complete user database'}
                </Typography>
              </Box>
            </Grid>
            <Grid item xs={12} sm={6}>
              <Box sx={{ pt: 2 }}>
                <TextField
                  fullWidth
                  label="Search by name"
                  variant="outlined"
                  size="medium"
                  value={searchTerm}
                  onChange={(e: React.ChangeEvent<HTMLInputElement>) => setSearchTerm(e.target.value)}
                  placeholder="Enter name to search..."
                />
              </Box>
            </Grid>
          </Grid>
          
          <Box sx={{ pt: 2 }}>
            <UserTable 
              searchTerm={searchTerm} 
              onSuccess={showSnackbar}
            />
          </Box>
        </Paper>
      </Box>

      {/* Enhanced Snackbar */}
      <Snackbar
        open={snackbar.open}
        autoHideDuration={6000}
        onClose={handleSnackbarClose}
        anchorOrigin={{ vertical: 'top', horizontal: 'right' }}
      >
        <Alert 
          onClose={handleSnackbarClose} 
          severity={snackbar.severity}
          sx={{ 
            width: '100%',
            borderRadius: '12px',
            boxShadow: '0 8px 32px rgba(0, 0, 0, 0.15)',
            border: '1px solid rgba(255, 255, 255, 0.8)',
            backdropFilter: 'blur(10px)',
          }}
        >
          {snackbar.message}
        </Alert>
      </Snackbar>
    </Container>
  );
};

export default UserManagement;
