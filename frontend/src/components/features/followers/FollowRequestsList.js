"use client";

import React, { useState, useEffect } from 'react';

export default function FollowRequestsList() {
  const [requests, setRequests] = useState([]);
  const [loading, setLoading] = useState(true);
  const [processingId, setProcessingId] = useState(null);
// 1. Fetch incoming pending requests
  useEffect(() => {
    const fetchRequests = async () => {
      try {
        const token = document.cookie
          .split('; ')
          .find(row => row.startsWith('token='))
          ?.split('=')[1];

        const response = await fetch('http://localhost:8080/api/follow-requests', {
          method: 'GET',
          headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${token}`
          }
        });
if (!response.ok) throw new Error('Failed to retrieve follow requests.');
        const data = await response.json();
        setRequests(data.requests || []);
      } catch (err) {
        console.error(err.message);
      } finally {
        setLoading(false);
      }
    };

    fetchRequests();
  }, []);
