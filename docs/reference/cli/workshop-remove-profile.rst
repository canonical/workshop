.. _ref_workshop_remove-profile:


.. meta::
   :description: Reference documentation for the 'workshop remove-profile' command

workshop remove-profile
-----------------------

Remove a workshop profile.

.. rubric:: Usage

.. code-block:: console

   $ workshop remove-profile <NAME> [flags]

.. rubric:: Description

This command deletes a profile. It fails if any of your workshops
was launched or refreshed with the profile, including the "default" profile.
Remove or refresh those workshops first.

.. rubric:: Examples

Remove the "dev-tools" profile:

.. code-block:: console

   $ workshop remove-profile dev-tools

