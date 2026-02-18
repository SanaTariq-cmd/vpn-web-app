#!/bin/bash

TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpZCI6IjY5OTM0YTVlZTBkMGFhNzNmMThjZTViMCIsImlhdCI6MTc3MTQxNzI0NiwiZXhwIjoxNzcyMDIyMDQ2fQ.Q3vZsOQVRy6pdIqwk-xnhQOhw9DxY8txns46wO2D_v8"

# Add Germany
curl -X POST https://vpn-backend-code-production.up.railway.app/api/v1/vpn/servers \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Germany VPN","country":"Germany","city":"Frankfurt","load":32,"status":"online","ip":"de-frankfurt.vpn.com"}'

# Add Portugal
curl -X POST https://vpn-backend-code-production.up.railway.app/api/v1/vpn/servers \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Portugal VPN","country":"Portugal","city":"Lisbon","load":18,"status":"online","ip":"pt-lisbon.vpn.com"}'

# Add UK
curl -X POST https://vpn-backend-code-production.up.railway.app/api/v1/vpn/servers \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"UK VPN","country":"United Kingdom","city":"London","load":54,"status":"online","ip":"uk-london.vpn.com"}'
