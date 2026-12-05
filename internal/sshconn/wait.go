package sshconn

// Wait blocks until the connection ends, whether we closed it or the network
// dropped it. The UI uses it to notice that a session has died.
func (c *Conn) Wait() error { return c.client.Wait() }