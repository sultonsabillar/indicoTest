import React, { useState } from 'react';
import {
  TextField,
  Button,
  Grid,
  Box,
  Alert,
  CircularProgress,
  Typography,
} from '@mui/material';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { userApi } from '../services/api';
import { CreateUserData, FormErrors } from '../types';

interface AddUserFormProps {
  onSuccess: (message: string, severity?: 'success' | 'error' | 'warning' | 'info') => void;
}

const AddUserForm: React.FC<AddUserFormProps> = ({ onSuccess }) => {
  const [formData, setFormData] = useState<CreateUserData>({
    name: '',
    email: '',
  });
  const [errors, setErrors] = useState<FormErrors>({});

  const queryClient = useQueryClient();

  const createUserMutation = useMutation({
    mutationFn: userApi.createUser,
    onSuccess: () => {
      // Invalidate and refetch users
      queryClient.invalidateQueries({ queryKey: ['users'] });
      setFormData({ name: '', email: '' });
      setErrors({});
      onSuccess('User created successfully!');
    },
    onError: (error: Error) => {
      onSuccess('Failed to create user. Please try again.', 'error');
    },
  });

  const validateForm = (): boolean => {
    const newErrors: FormErrors = {};
    
    if (!formData.name.trim()) {
      newErrors.name = 'Name is required';
    }
    
    if (!formData.email.trim()) {
      newErrors.email = 'Email is required';
    } else if (!/\S+@\S+\.\S+/.test(formData.email)) {
      newErrors.email = 'Please enter a valid email';
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = (e: React.FormEvent<HTMLFormElement>): void => {
    e.preventDefault();
    
    if (validateForm()) {
      // Add company field as required by the API structure
      const userData: CreateUserData = {
        ...formData,
        company: {
          name: 'New Company',
          catchPhrase: 'Default catchphrase',
          bs: 'Default business strategy'
        }
      };
      
      createUserMutation.mutate(userData);
    }
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>): void => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value
    }));
    
    // Clear error when user starts typing
    if (errors[name as keyof FormErrors]) {
      setErrors(prev => ({
        ...prev,
        [name]: ''
      }));
    }
  };

  return (
    <Box component="form" onSubmit={handleSubmit}>
      <Grid container spacing={3}>
        <Grid item xs={12} sm={6}>
          <Box sx={{ position: 'relative', minHeight: '70px' }}>
            <TextField
              fullWidth
              label="Full Name"
              name="name"
              value={formData.name}
              onChange={handleChange}
              error={!!errors.name}
              helperText={errors.name}
              disabled={createUserMutation.isPending}
              required
              variant="outlined"
              size="medium"
              placeholder="Enter full name"
            />
            {!errors.name && formData.name && (
              <Box sx={{
                position: 'absolute',
                right: '12px',
                top: '50%',
                transform: 'translateY(-50%)',
                width: '20px',
                height: '20px',
                borderRadius: '50%',
                background: 'linear-gradient(135deg, #10b981 0%, #34d399 100%)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                boxShadow: '0 2px 8px rgba(16, 185, 129, 0.3)',
              }}>
                <Typography variant="caption" sx={{ color: 'white', fontWeight: 700 }}>✓</Typography>
              </Box>
            )}
          </Box>
        </Grid>
        <Grid item xs={12} sm={6}>
          <Box sx={{ position: 'relative', minHeight: '70px' }}>
            <TextField
              fullWidth
              label="Email Address"
              name="email"
              type="email"
              value={formData.email}
              onChange={handleChange}
              error={!!errors.email}
              helperText={errors.email}
              disabled={createUserMutation.isPending}
              required
              variant="outlined"
              size="medium"
              placeholder="Enter email address"
            />
            {!errors.email && formData.email && (
              <Box sx={{
                position: 'absolute',
                right: '12px',
                top: '50%',
                transform: 'translateY(-50%)',
                width: '20px',
                height: '20px',
                borderRadius: '50%',
                background: 'linear-gradient(135deg, #10b981 0%, #34d399 100%)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                boxShadow: '0 2px 8px rgba(16, 185, 129, 0.3)',
              }}>
                <Typography variant="caption" sx={{ color: 'white', fontWeight: 700 }}>✓</Typography>
              </Box>
            )}
          </Box>
        </Grid>
        <Grid item xs={12}>
          <Box sx={{ 
            display: 'flex', 
            alignItems: 'center', 
            justifyContent: 'space-between',
            flexWrap: 'wrap',
            gap: 2,
            pt: 2
          }}>
            <Button
              type="submit"
              variant="contained"
              color="primary"
              disabled={createUserMutation.isPending}
              startIcon={createUserMutation.isPending ? <CircularProgress size={20} /> : null}
              sx={{
                minWidth: '160px',
                height: '48px',
                borderRadius: '12px',
                background: 'linear-gradient(135deg, #6366f1 0%, #818cf8 100%)',
                boxShadow: `
                  0 4px 16px rgba(99, 102, 241, 0.3),
                  0 2px 8px rgba(99, 102, 241, 0.2)
                `,
                '&:hover': {
                  background: 'linear-gradient(135deg, #4f46e5 0%, #6366f1 100%)',
                  boxShadow: `
                    0 6px 20px rgba(99, 102, 241, 0.4),
                    0 4px 12px rgba(99, 102, 241, 0.3)
                  `,
                  transform: 'translateY(-2px)',
                },
                '&:disabled': {
                  background: 'linear-gradient(135deg, #cbd5e1 0%, #94a3b8 100%)',
                  boxShadow: 'none',
                  transform: 'none',
                },
                transition: 'all 0.3s cubic-bezier(0.4, 0, 0.2, 1)',
              }}
            >
              {createUserMutation.isPending ? 'Creating...' : 'Add User'}
            </Button>
            
            {createUserMutation.isPending && (
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                <CircularProgress size={16} />
                <Typography variant="body2" color="textSecondary">
                  Processing your request...
                </Typography>
              </Box>
            )}
          </Box>
        </Grid>
      </Grid>
      
      {createUserMutation.isError && (
        <Alert 
          severity="error" 
          sx={{ 
            mt: 3,
            borderRadius: '12px',
            border: '1px solid rgba(239, 68, 68, 0.2)',
            background: 'rgba(239, 68, 68, 0.05)',
            backdropFilter: 'blur(10px)',
          }}
        >
          An error occurred while creating the user.
        </Alert>
      )}
    </Box>
  );
};

export default AddUserForm;
