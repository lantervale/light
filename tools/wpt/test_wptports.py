import unittest

import wptports


class Ports(unittest.TestCase):
    def test_runs_never_share_a_port(self):
        seen = {}
        for number in range(1, 10):
            for server, numbers in wptports.ports(number).items():
                for port in numbers:
                    self.assertEqual(seen.setdefault(port, number), number, f"{server} of run {number}")
        self.assertTrue(all(20100 <= port < 21000 for port in seen))

    def test_each_server_has_its_place(self):
        self.assertEqual(wptports.ports(3)["http"], [20300, 20301])
        self.assertEqual(wptports.ports(3)["https"], [20343, 20344])
        self.assertEqual(wptports.ports(3)["websocket-h3-https"], wptports.ports(3)["websocket-h3"])

    def test_unset_or_zero_keeps_wpts_ports(self):
        self.assertIsNone(wptports.from_environment({}))
        self.assertIsNone(wptports.from_environment({"WPT_PORTS": "0"}))
        self.assertEqual(wptports.from_environment({"WPT_PORTS": "2"}), wptports.ports(2))

    def test_out_of_range_is_refused(self):
        for number in (10, -1):
            with self.assertRaises(ValueError):
                wptports.ports(number)


if __name__ == "__main__":
    unittest.main()
