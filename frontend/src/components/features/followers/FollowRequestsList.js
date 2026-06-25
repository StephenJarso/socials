"use client";

import React, { useState, useEffect } from 'react';

export default function FollowRequestsList() {
  const [requests, setRequests] = useState([]);
  const [loading, setLoading] = useState(true);
  const [processingId, setProcessingId] = useState(null);
