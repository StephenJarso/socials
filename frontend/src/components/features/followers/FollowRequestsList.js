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

  return (
    <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
      <div className="p-4 border-b border-gray-100">
        <h2 className="text-sm font-bold text-gray-900 flex items-center space-x-2">
          <span>👥</span>
          <span>Follow Requests ({requests.length})</span>
        </h2>
      </div>

      <div className="divide-y divide-gray-100">
        {requests.map((req) => (
          <div key={req.id} className="p-4 flex items-center justify-between space-x-4 hover:bg-gray-50 transition">
            <div className="flex items-center space-x-3 overflow-hidden">
              <div className="w-9 h-9 bg-gradient-to-br from-amber-400 to-orange-500 text-white rounded-full flex items-center justify-center font-bold text-xs uppercase flex-shrink-0">
                {req.senderUsername[0]}
              </div>
              <div className="truncate">
                <p className="text-sm font-semibold text-gray-900 truncate">{req.senderUsername}</p>
                <p className="text-[11px] text-gray-400 truncate">Wants to see your updates</p>
              </div>
            </div>

            <div className="flex items-center space-x-2 flex-shrink-0">
              <button
                type="button"
                disabled={processingId !== null}
                onClick={() => handleDecision(req.id, 'accept')}
                className="px-2.5 py-1.5 bg-blue-600 hover:bg-blue-700 text-white font-semibold text-xs rounded-md shadow-sm transition disabled:opacity-50"
              >
                {processingId === req.id ? '...' : 'Accept'}
              </button>
              <button
                type="button"
                disabled={processingId !== null}
                onClick={() => handleDecision(req.id, 'decline')}
                className="px-2.5 py-1.5 bg-gray-100 hover:bg-gray-200 text-gray-700 font-semibold text-xs rounded-md transition disabled:opacity-50"
              >
                Decline
              </button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
