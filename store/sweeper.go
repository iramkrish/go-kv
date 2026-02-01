package store

import "time"

func (s *Store) StartSweeper(stop <-chan struct{}) {
	t := time.NewTicker(s.cfg.SweepInterval)
	go func() {
		for {
			select {
			case <-t.C:
				now := time.Now().UnixNano()
				for _, sh := range s.shards {
					sh.mu.Lock()
					for k, e := range sh.data {
						if e.expires > 0 && now > e.expires {
							delete(sh.data, k)
						}
					}
					sh.mu.Unlock()
				}
			case <-stop:
				t.Stop()
				return
			}
		}
	}()
}
