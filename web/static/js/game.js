class GobbletGame {
    constructor() {
        this.canvas = document.getElementById('gameCanvas');
        this.ctx = this.canvas.getContext('2d');
        this.ws = null;
        this.gameState = null;
        this.myPlayer = null;
        this.selectedPiece = null;
        this.selectedPosition = null;

        this.boardSize = 4;
        this.cellSize = 140;
        this.boardOffset = 20;

        this.initEventListeners();
        this.drawEmptyBoard();
    }

    initEventListeners() {
        document.getElementById('joinBtn').addEventListener('click', () => this.connect());
        document.getElementById('resetBtn').addEventListener('click', () => this.resetGame());
        this.canvas.addEventListener('click', (e) => this.handleCanvasClick(e));
    }

    connect() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/ws`;

        this.ws = new WebSocket(wsUrl);

        this.ws.onopen = () => {
            console.log('Connected to server');
            this.updateStatus('Connected', 'connected');
            this.joinGame();
        };

        this.ws.onmessage = (event) => {
            const message = JSON.parse(event.data);
            this.handleMessage(message);
        };

        this.ws.onerror = (error) => {
            console.error('WebSocket error:', error);
            this.updateStatus('Connection error', 'error');
        };

        this.ws.onclose = () => {
            console.log('Disconnected from server');
            this.updateStatus('Disconnected', 'error');
        };
    }

    joinGame() {
        this.sendMessage({
            type: 'join_game'
        });
        this.updateStatus('Looking for opponent...', 'waiting');
    }

    handleMessage(message) {
        console.log('Received message:', message);

        switch (message.type) {
            case 'join_game':
                this.updateStatus(message.message, 'waiting');
                break;

            case 'game_state':
                this.gameState = message.state;
                this.myPlayer = message.player;
                this.updateStatus('Game in progress', 'playing');
                this.updatePlayerInfo();
                this.updateTurnInfo();
                this.drawBoard();
                this.updateReserves();
                break;

            case 'error':
                alert('Error: ' + message.error);
                this.selectedPiece = null;
                this.selectedPosition = null;
                break;

            case 'game_over':
                this.gameState = message.state;
                this.drawBoard();
                this.updateReserves();
                const winner = message.state.Winner;
                let winnerText = 'Draw!';
                if (winner) {
                    winnerText = winner === this.myPlayer ? 'You won!' : 'You lost!';
                }
                this.updateStatus(`Game Over - ${winnerText}`, 'playing');
                document.getElementById('resetBtn').style.display = 'inline-block';
                break;
        }
    }

    sendMessage(message) {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify(message));
        }
    }

    handleCanvasClick(event) {
        if (!this.gameState || this.gameState.Winner) return;
        if (this.gameState.CurrentTurn !== this.myPlayer) {
            alert("It's not your turn!");
            return;
        }

        const rect = this.canvas.getBoundingClientRect();
        const x = event.clientX - rect.left;
        const y = event.clientY - rect.top;

        const col = Math.floor((x - this.boardOffset) / this.cellSize);
        const row = Math.floor((y - this.boardOffset) / this.cellSize);

        if (row >= 0 && row < 4 && col >= 0 && col < 4) {
            this.handleBoardClick(row, col);
        }
    }

    handleBoardClick(row, col) {
        const position = { Row: row, Col: col };

        // If we have a selected piece from reserve
        if (this.selectedPiece !== null && this.selectedPosition === null) {
            this.makeMove(null, position, this.selectedPiece);
            this.selectedPiece = null;
            return;
        }

        // If we're selecting a piece from the board
        const stack = this.gameState.Board[row][col];
        if (stack && stack.length > 0) {
            const topPiece = stack[stack.length - 1];

            // If it's our piece, select it
            if (topPiece.Owner === this.myPlayer) {
                this.selectedPosition = position;
                this.selectedPiece = topPiece.Size;
                this.drawBoard();
                return;
            }
        }

        // If we have a selected piece from board, move it
        if (this.selectedPosition !== null && this.selectedPiece !== null) {
            this.makeMove(this.selectedPosition, position, this.selectedPiece);
            this.selectedPosition = null;
            this.selectedPiece = null;
        }
    }

    selectReservePiece(size) {
        if (!this.gameState || this.gameState.Winner) return;
        if (this.gameState.CurrentTurn !== this.myPlayer) {
            alert("It's not your turn!");
            return;
        }

        const reserve = this.myPlayer === 'player1'
            ? this.gameState.PlayerOneReserve
            : this.gameState.PlayerTwoReserve;

        if (reserve[size] > 0) {
            this.selectedPiece = size;
            this.selectedPosition = null;
            this.updateReserves();
        }
    }

    makeMove(from, to, size) {
        const move = {
            To: to,
            Size: size
        };

        if (from) {
            move.From = from;
        }

        this.sendMessage({
            type: 'move',
            move: move
        });
    }

    drawBoard() {
        // Clear canvas
        this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);

        // Draw background
        this.ctx.fillStyle = '#f8f9fa';
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);

        // Draw grid
        for (let i = 0; i < this.boardSize; i++) {
            for (let j = 0; j < this.boardSize; j++) {
                const x = this.boardOffset + j * this.cellSize;
                const y = this.boardOffset + i * this.cellSize;

                // Cell background
                this.ctx.fillStyle = (i + j) % 2 === 0 ? '#e9ecef' : '#dee2e6';
                this.ctx.fillRect(x, y, this.cellSize, this.cellSize);

                // Cell border
                this.ctx.strokeStyle = '#adb5bd';
                this.ctx.lineWidth = 2;
                this.ctx.strokeRect(x, y, this.cellSize, this.cellSize);

                // Highlight selected position
                if (this.selectedPosition &&
                    this.selectedPosition.Row === i &&
                    this.selectedPosition.Col === j) {
                    this.ctx.fillStyle = 'rgba(255, 215, 0, 0.3)';
                    this.ctx.fillRect(x, y, this.cellSize, this.cellSize);
                }

                // Draw pieces
                if (this.gameState) {
                    const stack = this.gameState.Board[i][j];
                    if (stack && stack.length > 0) {
                        this.drawPieceStack(x + this.cellSize / 2, y + this.cellSize / 2, stack);
                    }
                }
            }
        }
    }

    drawPieceStack(centerX, centerY, stack) {
        // Draw only the top piece (with shadow for depth)
        const piece = stack[stack.length - 1];

        // Draw shadow for stack depth
        if (stack.length > 1) {
            for (let i = 0; i < Math.min(stack.length - 1, 3); i++) {
                const offset = (i + 1) * 3;
                this.ctx.fillStyle = 'rgba(0, 0, 0, 0.1)';
                this.ctx.beginPath();
                this.ctx.arc(centerX + offset, centerY + offset, this.getPieceRadius(piece.Size), 0, Math.PI * 2);
                this.ctx.fill();
            }
        }

        // Draw the top piece
        const color = piece.Owner === 'player1' ? '#e74c3c' : '#3498db';
        const radius = this.getPieceRadius(piece.Size);

        // Piece shadow
        this.ctx.shadowColor = 'rgba(0, 0, 0, 0.3)';
        this.ctx.shadowBlur = 10;
        this.ctx.shadowOffsetX = 3;
        this.ctx.shadowOffsetY = 3;

        // Piece body
        const gradient = this.ctx.createRadialGradient(
            centerX - radius / 3, centerY - radius / 3, radius / 4,
            centerX, centerY, radius
        );
        gradient.addColorStop(0, this.lightenColor(color, 20));
        gradient.addColorStop(1, color);

        this.ctx.fillStyle = gradient;
        this.ctx.beginPath();
        this.ctx.arc(centerX, centerY, radius, 0, Math.PI * 2);
        this.ctx.fill();

        // Reset shadow
        this.ctx.shadowColor = 'transparent';
        this.ctx.shadowBlur = 0;
        this.ctx.shadowOffsetX = 0;
        this.ctx.shadowOffsetY = 0;

        // Piece border
        this.ctx.strokeStyle = this.darkenColor(color, 20);
        this.ctx.lineWidth = 3;
        this.ctx.stroke();

        // Draw size indicator
        this.ctx.fillStyle = 'white';
        this.ctx.font = 'bold 16px Arial';
        this.ctx.textAlign = 'center';
        this.ctx.textBaseline = 'middle';
        const sizeText = ['S', 'M', 'L'][piece.Size];
        this.ctx.fillText(sizeText, centerX, centerY);

        // Stack count indicator
        if (stack.length > 1) {
            this.ctx.fillStyle = 'rgba(0, 0, 0, 0.6)';
            this.ctx.font = 'bold 12px Arial';
            this.ctx.fillText(`×${stack.length}`, centerX, centerY + radius + 12);
        }
    }

    getPieceRadius(size) {
        return [25, 35, 45][size];
    }

    lightenColor(color, percent) {
        const num = parseInt(color.slice(1), 16);
        const amt = Math.round(2.55 * percent);
        const R = (num >> 16) + amt;
        const G = (num >> 8 & 0x00FF) + amt;
        const B = (num & 0x0000FF) + amt;
        return '#' + (0x1000000 + (R < 255 ? R < 1 ? 0 : R : 255) * 0x10000 +
            (G < 255 ? G < 1 ? 0 : G : 255) * 0x100 +
            (B < 255 ? B < 1 ? 0 : B : 255))
            .toString(16).slice(1);
    }

    darkenColor(color, percent) {
        const num = parseInt(color.slice(1), 16);
        const amt = Math.round(2.55 * percent);
        const R = (num >> 16) - amt;
        const G = (num >> 8 & 0x00FF) - amt;
        const B = (num & 0x0000FF) - amt;
        return '#' + (0x1000000 + (R > 0 ? R : 0) * 0x10000 +
            (G > 0 ? G : 0) * 0x100 + (B > 0 ? B : 0))
            .toString(16).slice(1);
    }

    drawEmptyBoard() {
        this.gameState = null;
        this.drawBoard();
    }

    updateReserves() {
        if (!this.gameState) return;

        // Update Player 1 reserve
        const reserve1 = document.querySelector('#reserve-player1 .reserve-pieces');
        reserve1.innerHTML = this.createReserveHTML(
            this.gameState.PlayerOneReserve,
            'player1',
            this.myPlayer === 'player1'
        );

        // Update Player 2 reserve
        const reserve2 = document.querySelector('#reserve-player2 .reserve-pieces');
        reserve2.innerHTML = this.createReserveHTML(
            this.gameState.PlayerTwoReserve,
            'player2',
            this.myPlayer === 'player2'
        );

        // Add click listeners
        document.querySelectorAll('.piece').forEach(piece => {
            piece.addEventListener('click', () => {
                const size = parseInt(piece.dataset.size);
                this.selectReservePiece(size);
            });
        });
    }

    createReserveHTML(reserve, player, isMyReserve) {
        let html = '';
        const sizes = ['small', 'medium', 'large'];

        for (let i = 0; i < 3; i++) {
            const count = reserve[i];
            const sizeClass = sizes[i];
            const disabled = !isMyReserve || count === 0 || this.gameState.Winner;
            const selected = isMyReserve && this.selectedPiece === i && this.selectedPosition === null;

            for (let j = 0; j < count; j++) {
                html += `
                    <div class="piece ${sizeClass} ${player} ${disabled ? 'disabled' : ''} ${selected && j === 0 ? 'selected' : ''}"
                         data-size="${i}">
                        ${['S', 'M', 'L'][i]}
                    </div>
                `;
            }
        }

        if (html === '') {
            html = '<p style="color: #999;">No pieces remaining</p>';
        }

        return html;
    }

    updateStatus(message, statusClass) {
        const statusEl = document.getElementById('status');
        statusEl.textContent = message;
        statusEl.className = 'status ' + statusClass;
    }

    updatePlayerInfo() {
        const playerInfo = document.getElementById('playerInfo');
        const playerColor = this.myPlayer === 'player1' ? '🔴' : '🔵';
        const playerName = this.myPlayer === 'player1' ? 'Player 1' : 'Player 2';
        playerInfo.innerHTML = `You are: ${playerColor} ${playerName}`;
    }

    updateTurnInfo() {
        const turnInfo = document.getElementById('turnInfo');
        const isMyTurn = this.gameState.CurrentTurn === this.myPlayer;
        const turnText = isMyTurn ? "🎯 Your turn!" : "⏳ Opponent's turn";
        turnInfo.innerHTML = turnText;
        turnInfo.style.fontWeight = isMyTurn ? 'bold' : 'normal';
        turnInfo.style.color = isMyTurn ? '#28a745' : '#6c757d';
    }

    resetGame() {
        location.reload();
    }
}

// Initialize the game when the page loads
document.addEventListener('DOMContentLoaded', () => {
    window.game = new GobbletGame();
});
