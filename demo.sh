#!/bin/bash

# Orbit CLI Demo Script
# This script demonstrates how to use the Orbit CLI tool

echo "🚀 Orbit CLI Demo"
echo "=================="
echo ""

# Check if the binary exists
if [ ! -f "./bin/orbit" ]; then
    echo "❌ Orbit binary not found. Please run 'make build' first."
    exit 1
fi

echo "✅ Orbit binary found"
echo ""

# Show help
echo "📖 Showing help information:"
echo "----------------------------"
./bin/orbit --help
echo ""

# Run the application in mock mode first (for demonstration)
echo "🎭 Running Orbit CLI in mock mode (demonstration):"
echo "------------------------------------------------"
echo "This will show sample clusters without requiring real cloud credentials."
echo ""

# Run the application in mock mode
./bin/orbit --mock

echo ""
echo "🔍 Now running Orbit CLI with real cloud providers:"
echo "--------------------------------------------------"
echo "This will detect and validate your actual cloud credentials."
echo "Press Ctrl+C to exit if no credentials are configured."
echo ""

# Run the application with real providers
./bin/orbit

echo ""
echo "✨ Demo completed!"
echo ""
echo "To use Orbit with your cloud providers:"
echo "1. Configure AWS credentials: ~/.aws/credentials or environment variables"
echo "2. Configure GCP credentials: ~/.config/gcloud/ or GOOGLE_APPLICATION_CREDENTIALS"
echo "3. Configure Azure credentials: ~/.azure/ or environment variables"
echo "4. Run: ./bin/orbit" 