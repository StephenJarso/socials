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
// 2. Handle Action Flow (Accept / Decline)
  const handleDecision = async (requestId, action) => {
    try {
      setProcessingId(requestId);
      const token = document.cookie
        .split('; ')
        .find(row => row.startsWith('token='))
        ?.split('=')[1];

      const response = await fetch(`http://localhost:8080/api/follow-requests/${requestId}/${action}`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${token}`
        }
      });

      if (!response.ok) throw new Error(`Failed to ${action} request.`);
// Smoothly remove the item from the local state list immediately
      setRequests(prev => prev.filter(req => req.id !== requestId));
    } catch (err) {
      console.error(err.message);
    } finally {
      setProcessingId(null);
    }
  };

  if (loading) {
    return (
      <div className="p-4 space-y-3 bg-white rounded-xl border border-gray-100 shadow-sm animate-pulse">
        <div className="h-4 bg-gray-200 rounded w-1/3"></div>
        <div className="h-10 bg-gray-100 rounded"></div>
      </div>
    );
  }

  if (requests.length === 0) {
    return (
      <div className="p-6 text-center bg-white rounded-xl border border-gray-100 shadow-sm">
        <p className="text-sm text-gray-500 font-medium">No pending follow requests</p>
        <p className="text-xs text-gray-400 mt-0.5">When people ask to follow your private profile, they will show up here.</p>
      </div>
    );
  }
