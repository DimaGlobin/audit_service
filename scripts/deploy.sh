#!/bin/bash

# =============================================================================
# Audit Service Deployment Script
# =============================================================================

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_DIR"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

log_info() { echo -e "${BLUE}[INFO]${NC} $1"; }
log_success() { echo -e "${GREEN}[OK]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error() { echo -e "${RED}[ERROR]${NC} $1"; }

# =============================================================================
# Functions
# =============================================================================

show_help() {
    cat << EOF
Audit Service Deployment Script

Usage: ./scripts/deploy.sh [command]

Commands:
  start           Start full stack (Kafka, Nginx LB, 2x Audit Service)
  stop            Stop all services
  restart         Restart all services
  status          Show status of all services
  logs            Show logs (follow mode)
  
  producer-start  Start event producer
  producer-stop   Stop event producer
  
  active-active   Switch to Active/Active load balancing
  active-passive  Switch to Active/Passive load balancing
  
  monitoring      Start monitoring stack (Prometheus, Grafana)
  full            Start everything including monitoring
  
  clean           Stop and remove all containers and volumes
  
  help            Show this help message

Examples:
  ./scripts/deploy.sh start           # Start the main stack
  ./scripts/deploy.sh producer-start  # Start generating events
  ./scripts/deploy.sh full            # Start everything
  ./scripts/deploy.sh logs            # View logs

EOF
}

wait_for_service() {
    local service=$1
    local url=$2
    local max_attempts=${3:-30}
    local attempt=1
    
    log_info "Waiting for $service to be ready..."
    while [ $attempt -le $max_attempts ]; do
        if curl -s "$url" > /dev/null 2>&1; then
            log_success "$service is ready!"
            return 0
        fi
        echo -n "."
        sleep 2
        attempt=$((attempt + 1))
    done
    echo ""
    log_error "$service failed to start"
    return 1
}

wait_for_kafka() {
    local max_attempts=${1:-30}
    local attempt=1
    
    log_info "Waiting for Kafka to be ready..."
    while [ $attempt -le $max_attempts ]; do
        if docker exec audit-kafka kafka-broker-api-versions --bootstrap-server localhost:9092 > /dev/null 2>&1; then
            log_success "Kafka is ready!"
            return 0
        fi
        echo -n "."
        sleep 2
        attempt=$((attempt + 1))
    done
    echo ""
    log_error "Kafka failed to start"
    return 1
}

cmd_start() {
    log_info "Starting Audit Service stack..."
    
    # Start infrastructure
    log_info "Starting Zookeeper and Kafka..."
    docker-compose up -d zookeeper
    sleep 5
    docker-compose up -d kafka
    wait_for_kafka
    
    # Start database
    log_info "Starting PostgreSQL..."
    docker-compose up -d postgres
    sleep 5
    
    # Build and start application
    log_info "Building and starting Audit Service instances..."
    docker-compose build app-1 app-2
    docker-compose up -d app-1 app-2
    sleep 5
    
    # Start load balancer
    log_info "Starting Nginx load balancer..."
    docker-compose up -d nginx
    
    wait_for_service "Load Balancer" "http://localhost/health"
    
    echo ""
    log_success "Stack is running!"
    echo ""
    echo "┌─────────────────────────────────────────────────────┐"
    echo "│                   ENDPOINTS                         │"
    echo "├─────────────────────────────────────────────────────┤"
    echo "│  API (via Load Balancer)  http://localhost          │"
    echo "│  Health Check             http://localhost/health   │"
    echo "│  Metrics                  http://localhost/metrics  │"
    echo "│  Stats                    http://localhost/stats    │"
    echo "└─────────────────────────────────────────────────────┘"
    echo ""
    echo "To start generating events: ./scripts/deploy.sh producer-start"
}

cmd_stop() {
    log_info "Stopping all services..."
    docker-compose --profile producer --profile monitoring --profile tools --profile passive down
    log_success "All services stopped"
}

cmd_restart() {
    cmd_stop
    sleep 2
    cmd_start
}

cmd_status() {
    echo ""
    echo "=== Service Status ==="
    docker-compose ps
    echo ""
    
    echo "=== Load Balancer Health ==="
    curl -s http://localhost/health && echo " - OK" || echo " - FAIL"
    echo ""
    
    echo "=== Service Stats ==="
    curl -s http://localhost/stats 2>/dev/null | jq . 2>/dev/null || echo "Stats not available"
    echo ""
}

cmd_logs() {
    docker-compose logs -f
}

cmd_producer_start() {
    log_info "Starting event producer..."
    docker-compose --profile producer build producer
    docker-compose --profile producer up -d producer
    log_success "Producer started! Generating events..."
    echo ""
    echo "View producer logs: docker-compose --profile producer logs -f producer"
}

cmd_producer_stop() {
    log_info "Stopping event producer..."
    docker-compose --profile producer stop producer
    log_success "Producer stopped"
}

cmd_active_active() {
    log_info "Switching to Active/Active mode..."
    
    # Restore default nginx config
    if [ -f nginx/nginx.conf.default ]; then
        cp nginx/nginx.conf.default nginx/nginx.conf
    fi
    
    docker-compose restart nginx
    log_success "Load balancer is now in Active/Active mode"
    echo "  - app-1: Active"
    echo "  - app-2: Active"
}

cmd_active_passive() {
    log_info "Switching to Active/Passive mode..."
    
    # Backup current config
    cp nginx/nginx.conf nginx/nginx.conf.default 2>/dev/null || true
    
    # Use active/passive config
    cp nginx/nginx-active-passive.conf nginx/nginx.conf
    
    # Start standby instance
    docker-compose --profile passive up -d app-standby
    docker-compose restart nginx
    
    log_success "Load balancer is now in Active/Passive mode"
    echo "  - app-1: Primary (Active)"
    echo "  - app-standby: Backup (Passive)"
}

cmd_monitoring() {
    log_info "Starting monitoring stack..."
    docker-compose --profile monitoring up -d prometheus grafana
    
    wait_for_service "Prometheus" "http://localhost:9090/-/healthy"
    wait_for_service "Grafana" "http://localhost:3000/api/health"
    
    log_success "Monitoring is running!"
    echo ""
    echo "  Prometheus: http://localhost:9090"
    echo "  Grafana:    http://localhost:3000 (admin/admin)"
}

cmd_full() {
    cmd_start
    cmd_monitoring
    
    log_info "Starting Kafka UI..."
    docker-compose --profile tools up -d kafka-ui
    
    log_info "Starting event producer..."
    docker-compose --profile producer up -d producer
    
    echo ""
    log_success "Full stack is running!"
    echo ""
    echo "┌─────────────────────────────────────────────────────┐"
    echo "│                   ALL ENDPOINTS                     │"
    echo "├─────────────────────────────────────────────────────┤"
    echo "│  API (Load Balancer)      http://localhost          │"
    echo "│  Kafka UI                 http://localhost:8090     │"
    echo "│  Prometheus               http://localhost:9090     │"
    echo "│  Grafana                  http://localhost:3000     │"
    echo "└─────────────────────────────────────────────────────┘"
}

cmd_clean() {
    log_warn "This will remove all containers and volumes!"
    read -p "Are you sure? (y/N) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        log_info "Cleaning up..."
        docker-compose --profile producer --profile monitoring --profile tools --profile passive down -v --rmi local
        docker system prune -f
        log_success "Cleanup complete"
    else
        log_info "Cancelled"
    fi
}

# =============================================================================
# Main
# =============================================================================

case "${1:-help}" in
    start)          cmd_start ;;
    stop)           cmd_stop ;;
    restart)        cmd_restart ;;
    status)         cmd_status ;;
    logs)           cmd_logs ;;
    producer-start) cmd_producer_start ;;
    producer-stop)  cmd_producer_stop ;;
    active-active)  cmd_active_active ;;
    active-passive) cmd_active_passive ;;
    monitoring)     cmd_monitoring ;;
    full)           cmd_full ;;
    clean)          cmd_clean ;;
    help|--help|-h) show_help ;;
    *)
        log_error "Unknown command: $1"
        show_help
        exit 1
        ;;
esac





